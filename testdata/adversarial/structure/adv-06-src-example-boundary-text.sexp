(document (heading :level 1 :title ((plain-text "Source and example boundaries")) (section (src-block :language "sh" :value "echo \"#+end_example is literal here\"
echo \"| not | a | table |\"
") (example-block :value "#+begin_src text
inside example block
#+end_src
") (paragraph (plain-text "Paragraph after literal-looking end markers.")))))