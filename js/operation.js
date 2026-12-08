// Lazy string class since calculations are done on codepoints
export class OtterStr {
    _str;
    _codepoints;

    // In: (any_str OtterStr | String | "string" | Array | undefined)
    constructor(any_str) {
        if (any_str instanceof OtterStr) {
            this._str = any_str.str();
            this._codepoints = any_str.codepoints();
        } else if (any_str instanceof String) {
            this._str = any_str.toString();
        } else if (typeof any_str === "string") {
            this._str = any_str;
        } else if (any_str instanceof Array) {
            this._codepoints = any_str;
        } else if (any_str === undefined) {
            this._str = "";
        } else {
            throw new Error("unknown type passed to OtterStr()", { cause: "type=" + typeof any_str });
        }
    }

    str() {
        if (this._str === undefined) {
            this._str = this._codepoints.join('');
        }
        return this._str;
    }

    codepoints() {
        if (this._codepoints === undefined) {
            this._codepoints = [...this._str];
        }
        return this._codepoints;
    }

    length() {
        return this.codepoints().length;
    }

    append(other) {
        if (!(other instanceof OtterStr)) {
            other = new OtterStr(other)
        }
        return new OtterStr(this.str() + other.str())
    }

    clone() {
        return this.append("");
    }
}

export class OtterOperation {
    position = 0;
    delete = 0;
    insert;
    id = 0;

    // In: (position, _delete int, insert string | OtterStr, version int)
    constructor(position = 0, _delete = 0, insert = "", id = 0) {
        this.position = position;
        this.delete = _delete;
        if (insert instanceof OtterStr) {
            this.insert = insert
        } else {
            this.insert = new OtterStr(insert);
        }
        this.id = id;
    }

    length() {
        return this.insert.length();
    }

    clone() {
        return new OtterOperation(this.position, this.delete, this.insert.clone(), this.id);
    }
}

export function composeOperations(first, second) {
    if (first.delete === 0 && first.insert.str() === "") {
        return [second.clone(), true];
    }
    if (second.delete === 0 && second.insert.str() === "") {
        return [first.clone(), true];
    }

    let combined = new OtterOperation(first.position, 0, "", first.id);
    switch (true) {
    case first.position + first.length() === second.position:
        combined.delete = first.delete + second.delete;
        combined.insert = first.insert.append(second.insert);
        break;

    case first.position === second.position:
        let excess = Math.max(0, second.delete - first.length());
        let overlap = second.delete - excess;

        combined.delete = first.delete + excess;
        combined.insert = second.insert.append(first.insert.codepoints().slice(overlap).join(''));
        break;

    case first.position + first.length() > second.position && second.position > first.position:
        let offset = second.position - first.position;

        combined.delete = first.delete + Math.max(0, second.delete - (first.length() - offset));
        let half1 = new OtterStr(first.insert.codepoints().slice(0, offset).join(''));
        let half2 = new OtterStr(first.insert.codepoints().slice(offset + Math.min(second.delete, first.length() - offset)).join(''));
        combined.insert = half1.append(second.insert).append(half2);
        break;

    default:
        return [combined, false];
    }
    return [combined, true];
}

export function transformOperationPair(op, other) {
    let op1 = op.position;
    let op2 = op.position + op.delete;
    let other1 = other.position;
    let other2 = other.position + other.delete;


	if (other1 < op1 || (other1 === op1 && other2 > op2) || (other1 === op1 && other2 === op2 && other.id < op.id)) {
		let [otherAfterOp, opAfterOther] = transformOperationPair(other, op);
		return [opAfterOther, otherAfterOp];
	}

	let opAfterOther = op.clone();
	let otherAfterOp = other.clone();
	switch (true) {
	case op2 <= other1:
		otherAfterOp.position += op.length() - op.delete;
        break;

	case other1 < op2 && op2 < other2:
		opAfterOther.delete = other1 - op1;

		otherAfterOp.position = op1 + op.length();
		otherAfterOp.delete = other2 - op2;
        break;

	case op1 <= other1 && other2 <= op2:
		opAfterOther.delete += other.length() - other.delete;
		opAfterOther.insert = opAfterOther.insert.append(other.insert);

		otherAfterOp.position = op1 + op.length();
		otherAfterOp.delete = 0;
        break;
	}

    return [opAfterOther, otherAfterOp];
}

export function applyOperation(otterStr, op) {
    if (!(otterStr instanceof OtterStr)) {
        otterStr = new OtterStr(otterStr);
    }
    const cps = otterStr.codepoints();
    const newContent = [...cps.slice(0, op.position), ...op.insert.codepoints(), ...cps.slice(op.position + op.delete)];
    return new OtterStr(newContent);
}
