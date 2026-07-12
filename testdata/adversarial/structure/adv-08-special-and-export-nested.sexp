(document (heading :level 1 :title ((plain-text "Special block with ordinary contents")) (section (special-block :type "note" (paragraph (plain-text "Note paragraph before drawer.")) (drawer :drawer-name "INNER" (plain-list :type unordered (item :bullet "- " (paragraph (plain-text "item inside special drawer"))))) (table (table-row (table-cell (plain-text "a")) (table-cell (plain-text "b"))) (table-row :type rule) (table-row (table-cell (plain-text "1")) (table-cell (plain-text "2"))))) (export-block :type "LATEX" :value "\\begin{tabular}{ll}
a & b
\\end{tabular}
"))))