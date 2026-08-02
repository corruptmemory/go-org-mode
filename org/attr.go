package org

import "strings"

// AttrValues returns backend's raw #+ATTR_<backend>: value lines, in source
// order. Backend matching is case-insensitive; a missing backend is nil.
func (a *Affiliated) AttrValues(backend string) []string {
	var out []string
	for _, line := range a.Attrs {
		if strings.EqualFold(line.Backend, backend) {
			out = append(out, line.Value)
		}
	}
	return out
}

// AttrPlist merges backend's lines into a :key value… map: lines are
// joined by a single space, tokenized (see splitAttrTokens), and folded
// left to right — a token matching the key charset :[-a-zA-Z0-9_]+ begins
// a new key, its value is the space-joined tokens up to the next such key
// token, a key with no value maps to "", and a later occurrence of a key
// wins.
//
// This is a deliberately consumer-friendly reading of
// org-export-read-attribute, not a byte-for-byte port of it — it
// intentionally deviates in four ways:
//
//  1. Double-quoted values are unquoted here. ox's own
//     org-export-read-attribute leaves the quotes in the plist value;
//     they only get stripped later, when ox-html HTML-escapes the value
//     into output.
//  2. Tokenizing is quote-aware (splitAttrTokens keeps a quoted run
//     together before splitting). ox's own key-splitting is quote-blind —
//     it never groups quoted runs, so an embedded space inside quotes
//     would land as extra tokens under bare org-export-read-attribute.
//  3. A later occurrence of a key wins. That matches the end-to-end
//     ox-html pipeline, where multiple #+ATTR_HTML: lines are combined via
//     org-combine-plists (last-wins) before org-export-read-attribute ever
//     runs — it does NOT match a bare call to org-export-read-attribute
//     against a single already-flattened plist, which reads via
//     plist-get and is first-wins.
//  4. "nil" passes through as the literal string "nil" — converting it to
//     an actual nil/absent value is ox's business, not this reader's.
//
// A ':'-prefixed token is recognized as a key only when it matches
// :[-a-zA-Z0-9_]+ exactly (org-element's own charset for a plist key);
// any other ':'-token — e.g. ":a.b" — is an ordinary value/stray token,
// not a key boundary.
func (a *Affiliated) AttrPlist(backend string) map[string]string {
	tokens := splitAttrTokens(strings.Join(a.AttrValues(backend), " "))
	plist := map[string]string{}
	for i := 0; i < len(tokens); {
		if !isAttrPlistKeyToken(tokens[i]) {
			i++ // stray token before any key: ignored, like ox
			continue
		}
		key := tokens[i][1:]
		i++
		var vals []string
		for i < len(tokens) && !isAttrPlistKeyToken(tokens[i]) {
			vals = append(vals, tokens[i])
			i++
		}
		plist[key] = strings.Join(vals, " ")
	}
	return plist
}

// isAttrPlistKeyToken reports whether tok is a well-formed AttrPlist key
// token: ':' followed by one or more of [-a-zA-Z0-9_]. Anything else that
// merely starts with ':' (e.g. ":a.b") is an ordinary token, not a key.
func isAttrPlistKeyToken(tok string) bool {
	if len(tok) < 2 || tok[0] != ':' {
		return false
	}
	for i := 1; i < len(tok); i++ {
		c := tok[i]
		if !(c == '-' || c == '_' || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')) {
			return false
		}
	}
	return true
}

// splitAttrTokens space-splits s, re-joining a double-quoted run (a token
// opening with '"' absorbs following tokens until one closes with '"') and
// stripping the outer quotes — token-level quoting, exactly ox's reading;
// inner quotes are not escaped or unescaped. If an opening quote is never
// closed before the fields run out, the absorption is discarded and the
// original fields are emitted separately instead — ox's own tokenizer is
// quote-blind, so plain fields reproduce its (mis)reading of the line
// byte-exactly rather than swallowing the rest of the line into one token.
func splitAttrTokens(s string) []string {
	fields := strings.Fields(s)
	var out []string
	for i := 0; i < len(fields); i++ {
		f := fields[i]
		if strings.HasPrefix(f, `"`) && !(len(f) >= 2 && strings.HasSuffix(f, `"`)) {
			start := i
			closed := false
			for i+1 < len(fields) {
				i++
				f += " " + fields[i]
				if strings.HasSuffix(fields[i], `"`) {
					closed = true
					break
				}
			}
			if !closed {
				out = append(out, fields[start:i+1]...)
				continue
			}
		}
		if len(f) >= 2 && strings.HasPrefix(f, `"`) && strings.HasSuffix(f, `"`) {
			f = f[1 : len(f)-1]
		}
		out = append(out, f)
	}
	return out
}
