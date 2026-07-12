(document (section (example-block :value "* Star stays literal but unescaped in value
#+BEGIN_SRC sh
echo not a block
#+END_EXAMPLE
") (paragraph (plain-text "Paragraph after example."))))