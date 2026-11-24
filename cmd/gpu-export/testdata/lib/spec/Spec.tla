---- MODULE Spec ----
EXTENDS Naturals, FiniteSets, Ext, Local
VARIABLE x
Init == x = Zero
Next == x' = Inc(x) % 3
Inv == Cardinality({x}) = 1 /\ LocalOne = 1
====
