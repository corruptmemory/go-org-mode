(document (heading :level 1 :title ((plain-text "Latex environment nesting")) (section (footnote-definition :label "eq" (paragraph (plain-text "Equation follows.")) (latex-environment :value "\\begin{align}
a &= b + c
\\end{align}
") (plain-list :type unordered (item :bullet "- " (paragraph (plain-text "item after equation with") (entity :name "omicron")))) (drawer :drawer-name "MATH" (latex-environment :value "\\begin{equation}
x^2+y^2=z^2
\\end{equation}
") (table (table-row (table-cell (plain-text "after")) (table-cell (plain-text "env"))) (table-row :type rule) (table-row (table-cell (plain-text "cell")) (table-cell (latex-fragment :value "$x$")))))))))