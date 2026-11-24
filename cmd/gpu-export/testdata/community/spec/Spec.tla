---- MODULE Spec ----
EXTENDS Naturals, Statistics, Relation, Json
VARIABLE x
Init == x = 0
Next == x' = (x + 1) % 3
Inv == IsReflexive({<<0, 0>>, <<1, 1>>, <<2, 2>>}, 0..2) /\ x \in 0..2
====
