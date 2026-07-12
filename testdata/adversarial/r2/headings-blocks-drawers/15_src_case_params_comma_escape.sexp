(document (section (src-block :language "org" :value "* Not a heading inside src
#+BEGIN_EXAMPLE
literal begin still content
#+END_SRC
actual content after escaped end marker
") (paragraph (plain-text "After source."))))