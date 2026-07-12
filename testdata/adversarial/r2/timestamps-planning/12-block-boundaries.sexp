(document (section (example-block :value "Inside example <2026-07-11 Sat> should be literal.
") (paragraph (timestamp :type active :raw-value "<2026-07-12 Sun>") (plain-text "follows the block.")) (src-block :language "org" :value "Inside src [2026-07-13 Mon] should be literal.
") (paragraph (timestamp :type inactive :raw-value "[2026-07-14 Tue]") (plain-text "follows src."))))