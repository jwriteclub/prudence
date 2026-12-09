---- MODULE Spec ----
EXTENDS Naturals, Inner
VARIABLE x
Init == x = 0
Next == x' = (x + 1) % Limit
Inv == x < Limit
====
---- MODULE Inner ----
EXTENDS Base
====
---- MODULE Base ----
Limit == 3
====
