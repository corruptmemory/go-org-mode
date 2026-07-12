(document (heading :level 1 :title ((plain-text "Verse and literal boundaries")) (section (verse-block (plain-text "First") (italic (plain-text "verse")) (plain-text "line indented") (bold (plain-text "verse")) (plain-text "line Final verse line")) (example-block :value "#+begin_src sh
echo example
#+end_src
"))))