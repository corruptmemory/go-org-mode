(document (section (src-block :language "python" :value "print(\"hi\")
x = 1
") (example-block :value "literal text
more
") (export-block :type "HTML" :value "<b>raw</b>
") (quote-block (paragraph (plain-text "A quoted") (bold (plain-text "paragraph")) (plain-text "here.")) (paragraph (plain-text "Second quoted line."))) (center-block (paragraph (plain-text "Centered text.")))))
