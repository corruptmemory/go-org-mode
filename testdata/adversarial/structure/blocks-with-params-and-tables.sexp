(document (section (keyword :key "AUTHOR" :value "tester")) (heading :level 1 :title ((plain-text "Blocks with raw and parsed neighbors")) (section (src-block :language "go" :value "fmt.Println(\"hello\")
") (table (table-row (table-cell (plain-text "language")) (table-cell (plain-text "status"))) (table-row :type rule) (table-row (table-cell (plain-text "go")) (table-cell (plain-text "ok")))) (example-block :value "- not a list
| not | a table |
") (export-block :type "HTML" :value "<div class=\"raw\">raw export</div>
"))))