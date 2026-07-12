(document (heading :level 1 :title ((plain-text "Literal end marker pressure")) (section (src-block :language "sh" :value "echo \"#+end_example is just text here\"
echo \"| a | b |\"
") (example-block :value "#+end_src
* not a heading in example
") (paragraph (plain-text "After literal blocks.")))))