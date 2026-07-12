(document (section (export-block :type "LATEX" :value "\\begin{tabular}{ll}
a & b
\\end{tabular}
")) (heading :level 1 :commented :title ((plain-text "Hidden heading")) :tags (skip) (section (drawer :drawer-name "DRAWER" (paragraph (plain-text "Still parsed under commented heading."))) (paragraph (plain-text "Visible text in commented heading body.")))))