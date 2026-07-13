(document :begin 0 :end 277 :contents-begin 0 :contents-end 277 (heading :begin 0 :end 277 :contents-begin 32 :contents-end 277 :level 1 :title ((plain-text "Source and example boundaries")) (section :begin 32 :end 277 :contents-begin 32 :contents-end 277 (src-block :begin 32 :end 152 :post-blank 1 :language "sh" :value "echo \"#+end_example is literal here\"
echo \"| not | a | table |\"
") (example-block :begin 152 :end 231 :post-blank 1 :value "#+begin_src text
inside example block
#+end_src
") (paragraph :begin 231 :end 277 :contents-begin 231 :contents-end 276 :post-blank 1 (plain-text "Paragraph after literal-looking end markers.")))))