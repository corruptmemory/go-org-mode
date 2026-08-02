;;; org-oracle.el --- org-element -> jai-org-mode dump_tree S-expr  -*- lexical-binding: t; -*-

;;; Commentary:

;; Differential oracle for jai-org-mode.  Emits the SAME canonical S-expression
;; as the parser's `dump_tree(doc, canonical=true)', so tools/oracle-diff.sh can
;; diff our parser against Emacs `org-element' over a `.org' file.
;;
;; Only the v1-supported subset (document/section/paragraph/heading/link, the six
;; markups, plain text) is mapped faithfully.  Constructs we do not model yet are
;; dropped (return nil) — so the oracle is meaningful only over inputs restricted
;; to the supported subset, which grows as later phases land.

;;; Code:

(require 'org)
(require 'org-element)
(require 'subr-x)

(defconst org-oracle-known-types
  '("http" "https" "ftp" "mailto" "file" "id" "news" "doi" "elisp" "shell" "help")
  "Link TYPEs the jai parser recognizes (mirror of LINK_TYPES in object_parser.jai).")

(defun org-oracle--byte (pos)
  "0-based byte offset for buffer character position POS."
  (1- (position-bytes pos)))

(defun org-oracle--span-attrs (n)
  "Span attributes for element/object N, or \"\" for strings/nil."
  (if (or (null n) (stringp n)) ""
    (let* ((beg  (org-element-property :begin n))
           (end  (org-element-property :end n))
           (cbeg (org-element-property :contents-begin n))
           (cend (org-element-property :contents-end n))
           (pb   (or (org-element-property :post-blank n) 0))
           (pa   (org-element-property :post-affiliated n))
           (out  (format " :begin %d :end %d"
                         (org-oracle--byte beg) (org-oracle--byte end))))
      (when (and cbeg cend)
        (setq out (concat out (format " :contents-begin %d :contents-end %d"
                                      (org-oracle--byte cbeg) (org-oracle--byte cend)))))
      (when (> pb 0)
        (setq out (concat out (format " :post-blank %d" pb))))
      (when (and pa (/= pa beg))
        (setq out (concat out (format " :post-affiliated %d" (org-oracle--byte pa)))))
      out)))

(defun org-oracle--canon (s)
  "Collapse whitespace runs in S to single spaces and trim ends.
Mirrors canon_ws in dump.jai (applied to plain-text only)."
  (string-trim (replace-regexp-in-string "[ \t\n\r]+" " " s)))

(defun org-oracle--quote (s)
  "Double-quote S, escaping backslash and double-quote (mirrors quote in dump.jai)."
  (concat "\"" (replace-regexp-in-string "[\\\"]" "\\\\\\&" s) "\""))

(defun org-oracle--subtype (link)
  (pcase (org-element-property :format link)
    ('bracket "regular")
    ('plain "plain")
    ('angle "angle")
    (_ "regular")))

(defun org-oracle--inline (nodes)
  "Map NODES (objects) to dump strings, drop nils, join with single space.
Mirrors the title/desc joining in dump.jai (space between, none before first)."
  (mapconcat #'identity (delq nil (mapcar #'org-oracle--node nodes)) " "))

(defun org-oracle--contents (n)
  "Mirror dump_children: each child's dump prefixed with a single space."
  (mapconcat (lambda (c) (let ((s (org-oracle--node c))) (if s (concat " " s) "")))
             (org-element-contents n) ""))

(defun org-oracle--affiliated-attrs (n)
  "Return canonical affiliated attributes for element N."
  (let ((name    (org-element-property :name n))
        (caption (org-element-property :caption n))
        (out     ""))
    (when name
      (setq out (concat out " :name " (org-oracle--quote (org-oracle--canon name)))))
    (when caption
      (setq out (concat out " :caption (" (org-oracle--inline (caar caption)) ")")))
    (concat out (org-oracle--attr-keywords n))))

(defun org-oracle--attr-keywords (n)
  "Emit \" :attr_<backend> (\\\"v1\\\" ...)\" pairs for element N.
Backends alphabetical, values in source order, canonicalized+quoted like
:name — the byte-equality rule fixed in the attr-affiliated spec (mirrored
by writeAttrKeywords in dump.go; change both or neither). Scans the node's
raw property plist for :attr_* keys; skips values that are not lists of
strings (e.g. org 9.7's :standard-properties vector cannot match, but be
conservative)."
  (let ((ps (and (consp n) (nth 1 n)))
        (pairs nil)
        (out ""))
    (while ps
      (let ((k (car ps)) (v (cadr ps)))
        (when (and (symbolp k)
                   (string-prefix-p ":attr_" (symbol-name k))
                   (listp v) v
                   (seq-every-p #'stringp v))
          (push (cons (symbol-name k) v) pairs)))
      (setq ps (cddr ps)))
    (dolist (pair (sort pairs (lambda (a b) (string< (car a) (car b)))))
      (setq out (concat out " " (car pair) " ("
                        (mapconcat (lambda (s)
                                     (org-oracle--quote (org-oracle--canon s)))
                                   (cdr pair) " ")
                        ")")))
    out))

(defun org-oracle--headline (n)
  (let ((level (org-element-property :level n))
        (todo  (org-element-property :todo-keyword n))
        (prio  (org-element-property :priority n))
        (comm  (org-element-property :commentedp n))
        (title (org-element-property :title n))
        (tags  (org-element-property :tags n))
        (out   ""))
    (setq out (concat "(heading" (org-oracle--span-attrs n)
                      " :level " (number-to-string level)))
    (when todo (setq out (concat out " :todo " (org-oracle--quote todo))))
    (when prio (setq out (concat out (if (>= prio 65)
                                         (format " :priority %c" prio)
                                       (format " :priority %d" prio)))))
    (when comm (setq out (concat out " :commented")))
    (setq out (concat out " :title (" (org-oracle--inline title) ")"))
    (when tags (setq out (concat out " :tags (" (mapconcat #'identity tags " ") ")")))
    (concat out (org-oracle--contents n) ")")))

(defun org-oracle--link (n)
  (let ((type     (org-element-property :type n))
        (explicit (org-element-property :type-explicit-p n))
        (path     (org-element-property :path n))
        (desc     (org-element-contents n))
        (out      ""))
    (setq out (concat "(link" (org-oracle--span-attrs n)
                      " :subtype " (org-oracle--subtype n)))
    ;; The jai parser sets link_type from an explicit known-type prefix, plus
    ;; the bracket-only "custom-id" type ([[#id]] — org has :type-explicit-p nil).
    (when (or (and explicit (member (downcase type) org-oracle-known-types))
              (equal type "custom-id"))
      (setq out (concat out " :type " type)))
    (setq out (concat out " :path " (org-oracle--quote path)))
    (let ((so (org-element-property :search-option n)))
      (when so (setq out (concat out " :search-option " (org-oracle--quote so)))))
    (when desc (setq out (concat out " :desc (" (org-oracle--inline desc) ")")))
    (concat out ")")))

(defun org-oracle--item (n)
  "Mirror dump.jai's ITEM case: bullet, [checkbox], [counter], [tag], contents."
  (let ((bullet   (org-element-property :bullet n))
        (checkbox (org-element-property :checkbox n))
        (counter  (org-element-property :counter n))
        (tag      (org-element-property :tag n))
        (out      ""))
    (setq out (concat "(item" (org-oracle--span-attrs n)
                      " :bullet " (org-oracle--quote bullet)))
    (when checkbox (setq out (concat out " :checkbox " (symbol-name checkbox))))
    (when counter  (setq out (concat out " :counter " (number-to-string counter))))
    (when tag      (setq out (concat out " :tag (" (org-oracle--inline tag) ")")))
    (concat out (org-oracle--contents n) ")")))

(defun org-oracle--node (n)
  "Return the dump string for element/object N, or nil to skip."
  (cond
   ((stringp n)
    (let ((c (org-oracle--canon (substring-no-properties n))))
      (and (> (length c) 0) (format "(plain-text %s)" (org-oracle--quote c)))))
   ((null n) nil)
   (t
    (pcase (org-element-type n)
      ('org-data       (concat "(document" (org-oracle--span-attrs n)
                               (org-oracle--contents n) ")"))
      ('section        (concat "(section" (org-oracle--span-attrs n)
                               (org-oracle--contents n) ")"))
      ('paragraph      (concat "(paragraph" (org-oracle--span-attrs n)
                               (org-oracle--affiliated-attrs n)
                               (org-oracle--contents n) ")"))
      ('subscript      (concat "(subscript" (org-oracle--span-attrs n)
                               (org-oracle--contents n) ")"))
      ('superscript    (concat "(superscript" (org-oracle--span-attrs n)
                               (org-oracle--contents n) ")"))
      ('entity         (format "(entity%s :name %s)"
                               (org-oracle--span-attrs n)
                               (org-oracle--quote (org-element-property :name n))))
      ('bold           (concat "(bold" (org-oracle--span-attrs n)
                               (org-oracle--contents n) ")"))
      ('italic         (concat "(italic" (org-oracle--span-attrs n)
                               (org-oracle--contents n) ")"))
      ('underline      (concat "(underline" (org-oracle--span-attrs n)
                               (org-oracle--contents n) ")"))
      ('strike-through (concat "(strike-through" (org-oracle--span-attrs n)
                               (org-oracle--contents n) ")"))
      ('keyword        (concat "(keyword" (org-oracle--span-attrs n)
                               (org-oracle--affiliated-attrs n)
                               " :key " (org-oracle--quote (org-element-property :key n))
                               " :value " (org-oracle--quote (org-oracle--canon (org-element-property :value n))) ")"))
      ('src-block      (let ((lang (org-element-property :language n)))
                         (concat "(src-block"
                                 (org-oracle--span-attrs n)
                                 (org-oracle--affiliated-attrs n)
                                 (if (and lang (> (length lang) 0))
                                     (concat " :language " (org-oracle--quote lang)) "")
                                 " :value " (org-oracle--quote (or (org-element-property :value n) "")) ")")))
      ('example-block  (concat "(example-block"
                               (org-oracle--span-attrs n)
                               (org-oracle--affiliated-attrs n)
                               " :value "
                               (org-oracle--quote (or (org-element-property :value n) "")) ")"))
      ('export-block   (let ((ty (org-element-property :type n)))
                         (concat "(export-block"
                                 (org-oracle--span-attrs n)
                                 (org-oracle--affiliated-attrs n)
                                 (if (and ty (> (length ty) 0))
                                     (concat " :type " (org-oracle--quote ty)) "")
                                 " :value " (org-oracle--quote (or (org-element-property :value n) "")) ")")))
      ('property-drawer (concat "(property-drawer" (org-oracle--span-attrs n)
                                (org-oracle--affiliated-attrs n)
                                (org-oracle--contents n) ")"))
      ('node-property  (format "(node-property%s :key %s :value %s)"
                               (org-oracle--span-attrs n)
                               (org-oracle--quote (org-element-property :key n))
                               (org-oracle--quote (org-oracle--canon (or (org-element-property :value n) "")))))
      ('drawer         (concat "(drawer"
                               (org-oracle--span-attrs n)
                               (org-oracle--affiliated-attrs n)
                               " :drawer-name "
                               (org-oracle--quote (org-element-property :drawer-name n))
                               (org-oracle--contents n) ")"))
      ('quote-block    (concat "(quote-block" (org-oracle--span-attrs n)
                               (org-oracle--affiliated-attrs n)
                               (org-oracle--contents n) ")"))
      ('center-block   (concat "(center-block" (org-oracle--span-attrs n)
                               (org-oracle--affiliated-attrs n)
                               (org-oracle--contents n) ")"))
      ('verse-block    (concat "(verse-block" (org-oracle--span-attrs n)
                               (org-oracle--affiliated-attrs n)
                               (org-oracle--contents n) ")"))
      ('special-block  (concat "(special-block"
                               (org-oracle--span-attrs n)
                               (org-oracle--affiliated-attrs n)
                               " :type "
                               (org-oracle--quote (org-element-property :type n))
                               (org-oracle--contents n) ")"))
      ('code           (format "(code%s %s)"
                               (org-oracle--span-attrs n)
                               (org-oracle--quote (org-element-property :value n))))
      ('verbatim       (format "(verbatim%s %s)"
                               (org-oracle--span-attrs n)
                               (org-oracle--quote (org-element-property :value n))))
      ('plain-list     (concat "(plain-list"
                               (org-oracle--span-attrs n)
                               (org-oracle--affiliated-attrs n)
                               " :type "
                               (symbol-name (org-element-property :type n))
                               (org-oracle--contents n) ")"))
      ('item           (org-oracle--item n))
      ('table          (concat "(table" (org-oracle--span-attrs n)
                               (org-oracle--affiliated-attrs n)
                               (org-oracle--contents n) ")"))
      ('table-row      (if (eq (org-element-property :type n) 'rule)
                           (concat "(table-row" (org-oracle--span-attrs n) " :type rule)")
                         (concat "(table-row" (org-oracle--span-attrs n)
                                 (org-oracle--contents n) ")")))
      ('table-cell     (concat "(table-cell" (org-oracle--span-attrs n)
                               (org-oracle--contents n) ")"))
      ('footnote-reference
                       (let ((label (org-element-property :label n)))
                         (concat "(footnote-reference"
                                 (org-oracle--span-attrs n)
                                 (if (and label (> (length label) 0))
                                     (concat " :label " (org-oracle--quote label)) "")
                                 (org-oracle--contents n) ")")))
      ('footnote-definition
                       (concat "(footnote-definition"
                               (org-oracle--span-attrs n)
                               (org-oracle--affiliated-attrs n)
                               " :label "
                               (org-oracle--quote (org-element-property :label n))
                               (org-oracle--contents n) ")"))
      ('target         (format "(target%s :value %s)"
                               (org-oracle--span-attrs n)
                               (org-oracle--quote (org-element-property :value n))))
      ('export-snippet (format "(export-snippet%s :back-end %s :value %s)"
                               (org-oracle--span-attrs n)
                               (org-oracle--quote (org-element-property :back-end n))
                               (org-oracle--quote (or (org-element-property :value n) ""))))
      ('line-break     (concat "(line-break" (org-oracle--span-attrs n) ")"))
      ('timestamp      (format "(timestamp%s :type %s :raw-value %s)"
                               (org-oracle--span-attrs n)
                               (symbol-name (org-element-property :type n))
                               (org-oracle--quote (org-element-property :raw-value n))))
      ('latex-fragment (format "(latex-fragment%s :value %s)"
                               (org-oracle--span-attrs n)
                               (org-oracle--quote (org-element-property :value n))))
      ('latex-environment (concat "(latex-environment"
                                  (org-oracle--span-attrs n)
                                  (org-oracle--affiliated-attrs n)
                                  " :value "
                                  (org-oracle--quote (org-element-property :value n)) ")"))
      ('macro          (let* ((key  (org-element-property :key n))
                             (args (org-element-property :args n))
                             (out  (format "(macro%s :key %s"
                                           (org-oracle--span-attrs n)
                                           (org-oracle--quote key))))
                         (when args
                           (setq out (concat out " :args (" (mapconcat #'org-oracle--quote args " ") ")")))
                         (concat out ")")))
      ('headline       (org-oracle--headline n))
      ('link           (org-oracle--link n))
      ;; Unmodeled construct (citation, radio-target, ...): drop it.
      ;; Inputs for the oracle must stay within the supported subset.
      (_ nil)))))

;;;###autoload
(defun org-oracle-princ-file (path)
  "Parse PATH with org-element and `princ' the canonical dump S-expr.
No trailing newline (matches `$(build_debug/jorg dump --canonical FILE)'
after command substitution)."
  (with-temp-buffer
    (insert-file-contents path)
    (let ((org-inhibit-startup t)
          (org-element-use-cache nil))
      (org-mode)
      (princ (or (org-oracle--node (org-element-parse-buffer)) "")))))

(provide 'org-oracle)
;;; org-oracle.el ends here
