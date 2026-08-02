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

// AttrPlist merges backend's lines with org-export-read-attribute's reading
// semantics: lines joined by a single space, tokenized into :key value…
// pairs — a token starting with ':' begins a new key, the value is the
// space-joined tokens until the next key, a double-quoted value is unquoted
// and may contain spaces, a key with no value maps to "", and a later
// occurrence of a key wins. Values are passed through literally ("nil" is
// not special here — that conversion is ox's business, not the reader's).
func (a *Affiliated) AttrPlist(backend string) map[string]string {
	tokens := splitAttrTokens(strings.Join(a.AttrValues(backend), " "))
	plist := map[string]string{}
	for i := 0; i < len(tokens); {
		if !strings.HasPrefix(tokens[i], ":") || len(tokens[i]) < 2 {
			i++ // stray token before any key: ignored, like ox
			continue
		}
		key := tokens[i][1:]
		i++
		var vals []string
		for i < len(tokens) && !strings.HasPrefix(tokens[i], ":") {
			vals = append(vals, tokens[i])
			i++
		}
		plist[key] = strings.Join(vals, " ")
	}
	return plist
}

// splitAttrTokens space-splits s, re-joining a double-quoted run (a token
// opening with '"' absorbs following tokens until one closes with '"') and
// stripping the outer quotes — token-level quoting, exactly ox's reading;
// inner quotes are not escaped or unescaped.
func splitAttrTokens(s string) []string {
	fields := strings.Fields(s)
	var out []string
	for i := 0; i < len(fields); i++ {
		f := fields[i]
		if strings.HasPrefix(f, `"`) && !(len(f) >= 2 && strings.HasSuffix(f, `"`)) {
			for i+1 < len(fields) {
				i++
				f += " " + fields[i]
				if strings.HasSuffix(fields[i], `"`) {
					break
				}
			}
		}
		if len(f) >= 2 && strings.HasPrefix(f, `"`) && strings.HasSuffix(f, `"`) {
			f = f[1 : len(f)-1]
		}
		out = append(out, f)
	}
	return out
}
