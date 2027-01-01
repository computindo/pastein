/**
 * Lightweight, XSS-safe basic Markdown renderer (no headings, pure DOM nodes).
 * Supported: bold, italic, strikethrough, inline code, fenced code blocks,
 * bullet lists, numbered lists, blockquotes, horizontal rules, http/https links.
 */

function isSafeHttpUrl(raw: string): boolean {
    try {
        const parsed = new URL(raw.trim());
        return parsed.protocol === 'http:' || parsed.protocol === 'https:';
    } catch {
        return false;
    }
}

export function hasMarkdownSyntax(text: string): boolean {
    if (!text) return false;
    return (
        /^```/m.test(text) ||
        /`[^`\n]+`/.test(text) ||
        /(\*\*|__)(?!\s)([^\n]+?)(?<!\s)\1/.test(text) ||
        /~~(?!\s)([^\n~]+?)(?<!\s)~~/.test(text) ||
        /(?<!\*)\*(?!\s|\*)([^\n*]+?)(?<!\s|\*)\*(?!\*)/.test(text) ||
        /(?<![\w_])_(?!\s|_)([^\n_]+?)(?<!\s|_)_(?![\w_])/.test(text) ||
        /^\s*[-*] \S/m.test(text) ||
        /^\s*\d+\. \S/m.test(text) ||
        /^\s*>\s?\S/m.test(text) ||
        /^\s*(?:[-*_]\s*){3,}$/m.test(text) ||
        /\[([^\]\n]+)\]\((https?:\/\/[^\s)]+)\)/.test(text)
    );
}

interface InlineToken {
    index: number;
    length: number;
    node: Node;
}

function appendInline(parent: Node, input: string): void {
    let pos = 0;
    while (pos < input.length) {
        const rest = input.slice(pos);
        const candidates: InlineToken[] = [];

        const pushMatch = (re: RegExp, build: (m: RegExpExecArray) => Node | null): void => {
            const m = re.exec(rest);
            if (!m) return;
            const node = build(m);
            if (!node) return;
            candidates.push({ index: m.index, length: m[0].length, node });
        };

        pushMatch(/`([^`\n]+)`/, (m) => {
            const code = document.createElement('code');
            code.textContent = m[1];
            return code;
        });

        pushMatch(/\[([^\]\n]+)\]\((https?:\/\/[^\s)]+)\)/, (m) => {
            if (!isSafeHttpUrl(m[2])) return null;
            const a = document.createElement('a');
            a.href = m[2];
            a.target = '_blank';
            a.rel = 'noopener noreferrer';
            appendInline(a, m[1]);
            return a;
        });

        pushMatch(/(\*\*|__)(?!\s)([^\n]+?)(?<!\s)\1/, (m) => {
            const strong = document.createElement('strong');
            appendInline(strong, m[2]);
            return strong;
        });

        pushMatch(/~~(?!\s)([^\n~]+?)(?<!\s)~~/, (m) => {
            const del = document.createElement('del');
            appendInline(del, m[1]);
            return del;
        });

        pushMatch(/(?<!\*)\*(?!\s|\*)([^\n*]+?)(?<!\s|\*)\*(?!\*)/, (m) => {
            const em = document.createElement('em');
            appendInline(em, m[1]);
            return em;
        });

        pushMatch(/(?<![\w_])_(?!\s|_)([^\n_]+?)(?<!\s|_)_(?![\w_])/, (m) => {
            const em = document.createElement('em');
            appendInline(em, m[1]);
            return em;
        });

        if (candidates.length === 0) {
            parent.appendChild(document.createTextNode(rest));
            break;
        }

        candidates.sort((a, b) => a.index - b.index || b.length - a.length);
        const best = candidates[0];
        if (best.index > 0) {
            parent.appendChild(document.createTextNode(rest.slice(0, best.index)));
        }
        parent.appendChild(best.node);
        pos += best.index + best.length;
    }
}

export function renderMarkdown(container: HTMLElement, raw: string): void {
    container.replaceChildren();
    const lines = raw.replace(/\r\n?/g, '\n').split('\n');
    let i = 0;

    while (i < lines.length) {
        const line = lines[i];

        // Fenced code block: ```lang ... ```
        const fenceMatch = /^```([^\s`]*)\s*$/.exec(line.trimStart());
        if (fenceMatch) {
            const lang = fenceMatch[1];
            const buf: string[] = [];
            i++;
            while (i < lines.length && !/^```/.test(lines[i].trimStart())) {
                buf.push(lines[i]);
                i++;
            }
            if (i < lines.length) i++; // skip closing fence
            const pre = document.createElement('pre');
            const code = document.createElement('code');
            if (lang) code.setAttribute('data-lang', lang);
            code.textContent = buf.join('\n');
            pre.appendChild(code);
            container.appendChild(pre);
            continue;
        }

        // Blank line
        if (line.trim() === '') {
            i++;
            continue;
        }

        // Horizontal rule
        if (/^\s*(?:[-*_]\s*){3,}$/.test(line)) {
            container.appendChild(document.createElement('hr'));
            i++;
            continue;
        }

        // Blockquote
        if (/^\s*>/.test(line)) {
            const quoteLines: string[] = [];
            while (i < lines.length && /^\s*>/.test(lines[i])) {
                quoteLines.push(lines[i].replace(/^\s*> ?/, ''));
                i++;
            }
            const bq = document.createElement('blockquote');
            quoteLines.forEach((ql, idx) => {
                if (idx > 0) bq.appendChild(document.createElement('br'));
                appendInline(bq, ql);
            });
            container.appendChild(bq);
            continue;
        }

        // Unordered list
        if (/^\s*[-*] /.test(line)) {
            const ul = document.createElement('ul');
            while (i < lines.length && /^\s*[-*] /.test(lines[i])) {
                const li = document.createElement('li');
                appendInline(li, lines[i].replace(/^\s*[-*] /, ''));
                ul.appendChild(li);
                i++;
            }
            container.appendChild(ul);
            continue;
        }

        // Ordered list
        if (/^\s*\d+\. /.test(line)) {
            const ol = document.createElement('ol');
            while (i < lines.length && /^\s*\d+\. /.test(lines[i])) {
                const li = document.createElement('li');
                appendInline(li, lines[i].replace(/^\s*\d+\. /, ''));
                ol.appendChild(li);
                i++;
            }
            container.appendChild(ol);
            continue;
        }

        // Paragraph / plain text lines (headings # intentionally NOT parsed)
        const p = document.createElement('p');
        const pLines: string[] = [];
        while (
            i < lines.length &&
            lines[i].trim() !== '' &&
            !/^```/.test(lines[i].trimStart()) &&
            !/^\s*(?:[-*_]\s*){3,}$/.test(lines[i]) &&
            !/^\s*>/.test(lines[i]) &&
            !/^\s*[-*] /.test(lines[i]) &&
            !/^\s*\d+\. /.test(lines[i])
        ) {
            pLines.push(lines[i]);
            i++;
        }
        pLines.forEach((pl, idx) => {
            if (idx > 0) p.appendChild(document.createElement('br'));
            appendInline(p, pl);
        });
        container.appendChild(p);
    }
}
