import hljs from "./vendor/highlight.min.js";

import { OtterTextareaClient } from "./textareaclient.js";

export class OtterHighlightClient extends OtterTextareaClient {
    // Needed for hljs.
    pre = null;
    code = null;

    constructor(container_id) {
        // Make hljs pieces and textarea.
        const container = document.getElementById(container_id);
        container.classList.add("otter-editor"); 

        const pre = document.createElement("pre");
        const code = document.createElement("code");
        code.className = "hljs";
        pre.appendChild(code);

        const textarea = document.createElement("textarea");
        textarea.id = `${container_id}-input`;
        textarea.spellcheck = false;
        container.append(pre, textarea);
        
        // Init TextareaClient with created textarea.
        super(textarea.id);

        this.pre = pre;
        this.code = code;

        this.textarea.addEventListener("input", () => {
            this.highlight(this.textarea.value);
            this.syncScroll();
        });
        this.textarea.addEventListener("scroll", () => {
            this.syncScroll();
        });
        // Prevents tab from moving to searchbar.
        this.textarea.addEventListener("keydown", (e) => {
            if (e.key === "Tab") {
                e.preventDefault();
                this.textarea.setRangeText(
                    "\t",
                    this.textarea.selectionStart,
                    this.textarea.selectionEnd,
                    "end",
                );
                this.textarea.dispatchEvent(new Event("input"));
            }
        });
    }

    setContent(content) {
        super.setContent(content);
        this.highlight(content);
        this.syncScroll();
    }

    applyOperation(op) {
        super.applyOperation(op);
        this.highlight(this.true_content.str());
        this.syncScroll();
    }

    // Defined only in super.
    // onChange()
        
    highlight(text) {
        const pad = text.endsWith("\n") ? " " : "";
        this.code.innerHTML = hljs.highlight(text, {language: "bash"}).value + pad;
    }

    syncScroll() {
        this.pre.scrollTop = this.textarea.scrollTop;
        this.pre.scrollLeft = this.textarea.scrollLeft;
    }
}
