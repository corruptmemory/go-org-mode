(document (section (paragraph (plain-text "Inline math") (latex-fragment :value "\\(x^2\\)") (plain-text "and display") (latex-fragment :value "\\[E=mc^2\\]") (plain-text "in a sentence.")) (paragraph (plain-text "Double dollar") (latex-fragment :value "$$a+b$$") (plain-text "and a command") (latex-fragment :value "\\sqrt{2}") (plain-text "plus") (latex-fragment :value "\\cmd[opt]{arg}") (plain-text "here.")) (paragraph (plain-text "A known entity") (entity :name "alpha") (plain-text "stays an entity, not a fragment.")) (latex-environment :name "eq-one" :value "\\begin{equation}
E = mc^2
\\end{equation}
") (latex-environment :value "\\begin{align}
a &= b \\\\
c &= d
\\end{align}
")))
