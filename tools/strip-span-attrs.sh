#!/bin/sh
sed '
s/ :begin [0-9][0-9]* :end [0-9][0-9]*//g
s/ :contents-begin [0-9][0-9]* :contents-end [0-9][0-9]*//g
s/ :post-blank [0-9][0-9]*//g
s/ :post-affiliated [0-9][0-9]*//g
'
