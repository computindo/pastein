import { defaultKeymap, history, historyKeymap } from '@codemirror/commands';
import { EditorState, Prec, RangeSetBuilder } from '@codemirror/state';
import {
    Decoration,
    type DecorationSet,
    EditorView,
    ViewPlugin,
    type ViewUpdate,
    WidgetType,
    drawSelection,
    keymap,
    placeholder as cmPlaceholder,
} from '@codemirror/view';

export interface LiveEditorOptions {
    placeholder?: string;
    onChange?: (value: string) => void;
    onEnterSubmit?: () => void;
}

export interface LiveEditorHandle {
    getValue(): string;
    setValue(value: string): void;
    focus(): void;
    destroy(): void;
}

class BulletWidget extends WidgetType {
    toDOM(): HTMLElement {
        const span = document.createElement('span');
        span.className = 'cm-md-bullet';
        span.textContent = '• ';
        span.setAttribute('aria-hidden', 'true');
        return span;
    }

    ignoreEvent(): boolean {
        return false;
    }
}

class HrWidget extends WidgetType {
    toDOM(): HTMLElement {
        const wrap = document.createElement('span');
        wrap.className = 'cm-md-hr-wrap';
        wrap.setAttribute('aria-hidden', 'true');
        const line = document.createElement('span');
        line.className = 'cm-md-hr';
        wrap.appendChild(line);
        return wrap;
    }

    ignoreEvent(): boolean {
        return false;
    }
}

const bulletDeco = Decoration.replace({ widget: new BulletWidget() });
const hrDeco = Decoration.replace({ widget: new HrWidget() });
const hideDeco = Decoration.replace({});

const codeblockLineDeco = Decoration.line({ class: 'cm-md-codeblock-line' });
const fenceLineDeco = Decoration.line({ class: 'cm-md-fence-line' });
const quoteLineDeco = Decoration.line({ class: 'cm-md-quote-line' });
const listLineDeco = Decoration.line({ class: 'cm-md-list-line' });

const inlineCodeMark = Decoration.mark({ class: 'cm-md-inline-code' });
const boldMark = Decoration.mark({ class: 'cm-md-bold' });
const italicMark = Decoration.mark({ class: 'cm-md-italic' });
const strikeMark = Decoration.mark({ class: 'cm-md-strike' });
const linkMark = Decoration.mark({ class: 'cm-md-link' });
const listNumMark = Decoration.mark({ class: 'cm-md-list-num' });
const markerMutedMark = Decoration.mark({ class: 'cm-md-marker' });

interface DecoEntry {
    from: number;
    to: number;
    deco: Decoration;
    kind: 0 | 1; // 0 = line, 1 = inline/replace
}

function isRangeTouched(state: EditorState, from: number, to: number): boolean {
    for (const r of state.selection.ranges) {
        if (r.from <= to && r.to >= from) return true;
    }
    return false;
}

function isMarkerStrictlyTouched(state: EditorState, from: number, to: number): boolean {
    for (const r of state.selection.ranges) {
        if (r.empty) {
            // Caret at `to` means the user just finished typing the marker and is typing content.
            if (r.from >= from && r.from < to) return true;
        } else if (r.from < to && r.to > from) {
            return true;
        }
    }
    return false;
}

function insertNewlineWithList(view: EditorView): boolean {
    if (view.composing) return false;
    const { state } = view;
    if (state.selection.ranges.length !== 1) return false;
    const sel = state.selection.main;
    const line = state.doc.lineAt(sel.from);

    // Bullet list continuation: "- item" or "* item"
    const bulletMatch = /^(\s*)([-*]) (.*)$/.exec(line.text);
    if (bulletMatch) {
        const markerEnd = line.from + bulletMatch[1].length + 2;
        if (sel.from < markerEnd) return false;
        if (sel.empty && sel.from === line.to && bulletMatch[3].trim() === '') {
            view.dispatch({
                changes: { from: line.from, to: line.to, insert: '' },
                selection: { anchor: line.from },
                scrollIntoView: true,
            });
            return true;
        }
        const insert = `\n${bulletMatch[1]}${bulletMatch[2]} `;
        view.dispatch({
            changes: { from: sel.from, to: sel.to, insert },
            selection: { anchor: sel.from + insert.length },
            scrollIntoView: true,
        });
        return true;
    }

    // Numbered list continuation: "1. item" -> "2. "
    const numMatch = /^(\s*)(\d+)\. (.*)$/.exec(line.text);
    if (numMatch) {
        const markerEnd = line.from + numMatch[1].length + numMatch[2].length + 2;
        if (sel.from < markerEnd) return false;
        if (sel.empty && sel.from === line.to && numMatch[3].trim() === '') {
            view.dispatch({
                changes: { from: line.from, to: line.to, insert: '' },
                selection: { anchor: line.from },
                scrollIntoView: true,
            });
            return true;
        }
        const nextNum = parseInt(numMatch[2], 10) + 1;
        const insert = `\n${numMatch[1]}${nextNum}. `;
        view.dispatch({
            changes: { from: sel.from, to: sel.to, insert },
            selection: { anchor: sel.from + insert.length },
            scrollIntoView: true,
        });
        return true;
    }

    return false;
}

function isSafeUrl(url: string): boolean {
    return /^https?:\/\/\S+$/i.test(url.trim());
}

function collectInlineDecorations(
    state: EditorState,
    text: string,
    lineFrom: number,
    out: DecoEntry[],
): void {
    const occupied: Array<[number, number]> = [];
    const overlaps = (start: number, end: number): boolean =>
        occupied.some(([s, e]) => start < e && end > s);
    const claim = (start: number, end: number): void => {
        occupied.push([start, end]);
    };

    const addPair = (
        matchStart: number,
        matchEnd: number,
        openLen: number,
        closeLen: number,
        mark: Decoration,
    ): void => {
        const absFrom = lineFrom + matchStart;
        const absTo = lineFrom + matchEnd;
        const innerFrom = absFrom + openLen;
        const innerTo = absTo - closeLen;
        if (innerFrom >= innerTo) return;
        const touched = isRangeTouched(state, absFrom, absTo);
        if (touched) {
            out.push({ from: absFrom, to: innerFrom, deco: markerMutedMark, kind: 1 });
            out.push({ from: innerFrom, to: innerTo, deco: mark, kind: 1 });
            out.push({ from: innerTo, to: absTo, deco: markerMutedMark, kind: 1 });
        } else {
            out.push({ from: absFrom, to: innerFrom, deco: hideDeco, kind: 1 });
            out.push({ from: innerFrom, to: innerTo, deco: mark, kind: 1 });
            out.push({ from: innerTo, to: absTo, deco: hideDeco, kind: 1 });
        }
        claim(matchStart, matchEnd);
    };

    // 1. Inline code: `code`
    const codeRe = /`([^`\n]+)`/g;
    let m: RegExpExecArray | null;
    while ((m = codeRe.exec(text)) !== null) {
        const start = m.index;
        const end = start + m[0].length;
        if (overlaps(start, end)) continue;
        addPair(start, end, 1, 1, inlineCodeMark);
    }

    // 2. Safe links: [label](https://...)
    const linkRe = /\[([^\]\n]+)\]\((https?:\/\/[^\s)]+)\)/g;
    while ((m = linkRe.exec(text)) !== null) {
        const start = m.index;
        const end = start + m[0].length;
        if (overlaps(start, end) || !isSafeUrl(m[2])) continue;
        const labelStart = start + 1;
        const labelEnd = labelStart + m[1].length;
        const absFrom = lineFrom + start;
        const absTo = lineFrom + end;
        const absLabelFrom = lineFrom + labelStart;
        const absLabelTo = lineFrom + labelEnd;
        const touched = isRangeTouched(state, absFrom, absTo);
        if (touched) {
            out.push({ from: absFrom, to: absLabelFrom, deco: markerMutedMark, kind: 1 });
            out.push({ from: absLabelFrom, to: absLabelTo, deco: linkMark, kind: 1 });
            out.push({ from: absLabelTo, to: absTo, deco: markerMutedMark, kind: 1 });
        } else {
            out.push({ from: absFrom, to: absLabelFrom, deco: hideDeco, kind: 1 });
            out.push({ from: absLabelFrom, to: absLabelTo, deco: linkMark, kind: 1 });
            out.push({ from: absLabelTo, to: absTo, deco: hideDeco, kind: 1 });
        }
        claim(start, end);
    }

    // 3. Bold: **text** or __text__
    const boldRe = /(\*\*|__)(?!\s)([^\n]+?)(?<!\s)\1/g;
    while ((m = boldRe.exec(text)) !== null) {
        const start = m.index;
        const end = start + m[0].length;
        if (overlaps(start, end)) continue;
        addPair(start, end, 2, 2, boldMark);
    }

    // 4. Strikethrough: ~~text~~
    const strikeRe = /~~(?!\s)([^\n~]+?)(?<!\s)~~/g;
    while ((m = strikeRe.exec(text)) !== null) {
        const start = m.index;
        const end = start + m[0].length;
        if (overlaps(start, end)) continue;
        addPair(start, end, 2, 2, strikeMark);
    }

    // 5. Italic: *text* or _text_ (avoid matching inside words for underscore)
    const italicStarRe = /(?<!\*)\*(?!\s|\*)([^\n*]+?)(?<!\s|\*)\*(?!\*)/g;
    while ((m = italicStarRe.exec(text)) !== null) {
        const start = m.index;
        const end = start + m[0].length;
        if (overlaps(start, end)) continue;
        addPair(start, end, 1, 1, italicMark);
    }

    const italicUnderRe = /(?<![\w_])_(?!\s|_)([^\n_]+?)(?<!\s|_)_(?![\w_])/g;
    while ((m = italicUnderRe.exec(text)) !== null) {
        const start = m.index;
        const end = start + m[0].length;
        if (overlaps(start, end)) continue;
        addPair(start, end, 1, 1, italicMark);
    }
}

function buildDecorations(view: EditorView): DecorationSet {
    const { state } = view;
    const doc = state.doc;
    const entries: DecoEntry[] = [];
    let inFence = false;

    for (let lineNo = 1; lineNo <= doc.lines; lineNo++) {
        const line = doc.line(lineNo);
        const text = line.text;
        const lineTouched = isRangeTouched(state, line.from, line.to);

        // Fenced code block open/close: ```lang or ```
        if (/^```/.test(text.trimStart())) {
            entries.push({ from: line.from, to: line.from, deco: fenceLineDeco, kind: 0 });
            if (!lineTouched && text.length > 0) {
                entries.push({ from: line.from, to: line.to, deco: markerMutedMark, kind: 1 });
            }
            inFence = !inFence;
            continue;
        }

        if (inFence) {
            entries.push({ from: line.from, to: line.from, deco: codeblockLineDeco, kind: 0 });
            continue;
        }

        // Horizontal rule: ---, ***, ___
        if (/^(\s*)(?:[-*_]\s*){3,}$/.test(text)) {
            if (!lineTouched) {
                entries.push({ from: line.from, to: line.to, deco: hrDeco, kind: 1 });
            } else {
                entries.push({ from: line.from, to: line.to, deco: markerMutedMark, kind: 1 });
            }
            continue;
        }

        let inlineStartOffset = 0;

        // Blockquote: > quote
        const quoteMatch = /^(\s*> ?)/.exec(text);
        if (quoteMatch) {
            entries.push({ from: line.from, to: line.from, deco: quoteLineDeco, kind: 0 });
            const markerLen = quoteMatch[1].length;
            const absEnd = line.from + markerLen;
            if (!isMarkerStrictlyTouched(state, line.from, absEnd)) {
                entries.push({ from: line.from, to: absEnd, deco: hideDeco, kind: 1 });
            } else {
                entries.push({ from: line.from, to: absEnd, deco: markerMutedMark, kind: 1 });
            }
            inlineStartOffset = markerLen;
        } else {
            // Unordered list: - item / * item (no headings # parsed)
            const bulletMatch = /^(\s*)([-*] )/.exec(text);
            if (bulletMatch) {
                entries.push({ from: line.from, to: line.from, deco: listLineDeco, kind: 0 });
                const markerFrom = line.from + bulletMatch[1].length;
                const markerTo = markerFrom + bulletMatch[2].length;
                if (!isMarkerStrictlyTouched(state, markerFrom, markerTo)) {
                    entries.push({ from: markerFrom, to: markerTo, deco: bulletDeco, kind: 1 });
                } else {
                    entries.push({ from: markerFrom, to: markerTo, deco: markerMutedMark, kind: 1 });
                }
                inlineStartOffset = bulletMatch[1].length + bulletMatch[2].length;
            } else {
                // Ordered list: 1. item
                const numMatch = /^(\s*)(\d+\. )/.exec(text);
                if (numMatch) {
                    entries.push({ from: line.from, to: line.from, deco: listLineDeco, kind: 0 });
                    const markerFrom = line.from + numMatch[1].length;
                    const markerTo = markerFrom + numMatch[2].length;
                    entries.push({ from: markerFrom, to: markerTo, deco: listNumMark, kind: 1 });
                    inlineStartOffset = numMatch[1].length + numMatch[2].length;
                }
            }
        }

        if (inlineStartOffset < text.length) {
            collectInlineDecorations(
                state,
                text.slice(inlineStartOffset),
                line.from + inlineStartOffset,
                entries,
            );
        }
    }

    entries.sort((a, b) => {
        if (a.from !== b.from) return a.from - b.from;
        if (a.kind !== b.kind) return a.kind - b.kind;
        return a.to - b.to;
    });

    const builder = new RangeSetBuilder<Decoration>();
    for (const e of entries) {
        builder.add(e.from, e.to, e.deco);
    }
    return builder.finish();
}

const liveMarkdownPlugin = ViewPlugin.fromClass(
    class {
        decorations: DecorationSet;

        constructor(view: EditorView) {
            this.decorations = buildDecorations(view);
        }

        update(update: ViewUpdate): void {
            if (update.docChanged || update.selectionSet || update.viewportChanged) {
                this.decorations = buildDecorations(update.view);
            }
        }
    },
    {
        decorations: (v) => v.decorations,
    },
);

export function createLiveEditor(
    parent: HTMLElement,
    options: LiveEditorOptions = {},
): LiveEditorHandle {
    const enterBinding = Prec.high(
        keymap.of([
            {
                key: 'Shift-Enter',
                run: (view) => insertNewlineWithList(view),
            },
            {
                key: 'Enter',
                run: (view) => {
                    if (view.composing) return false;
                    if (options.onEnterSubmit && window.matchMedia('(pointer: fine)').matches) {
                        options.onEnterSubmit();
                        return true;
                    }
                    return insertNewlineWithList(view);
                },
            },
        ]),
    );

    const state = EditorState.create({
        doc: '',
        extensions: [
            history(),
            drawSelection(),
            EditorView.lineWrapping,
            enterBinding,
            keymap.of([...defaultKeymap, ...historyKeymap]),
            cmPlaceholder(options.placeholder ?? 'Tempel teks atau file...'),
            liveMarkdownPlugin,
            EditorView.contentAttributes.of({
                'aria-label': 'Isi paste',
                spellcheck: 'false',
                autocorrect: 'off',
                autocapitalize: 'off',
            }),
            EditorView.updateListener.of((update) => {
                if (update.docChanged && options.onChange) {
                    options.onChange(update.state.doc.toString());
                }
            }),
        ],
    });

    const view = new EditorView({ state, parent });

    return {
        getValue(): string {
            return view.state.doc.toString();
        },
        setValue(value: string): void {
            view.dispatch({
                changes: { from: 0, to: view.state.doc.length, insert: value },
                selection: { anchor: value.length },
            });
        },
        focus(): void {
            view.focus();
        },
        destroy(): void {
            view.destroy();
        },
    };
}
