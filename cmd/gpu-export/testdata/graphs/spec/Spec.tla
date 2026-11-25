---- MODULE Spec ----
EXTENDS Naturals, Graphs
U == INSTANCE UndirectedGraphs
VARIABLE x
Init == x = 0
Next == x' = x
Inv == /\ AreConnectedIn(1, 2, [node |-> {1, 2}, edge |-> {<<1, 2>>}])
       /\ U!ConnectedComponents([node |-> {1, 2}, edge |-> {{1, 2}}]) = {{1, 2}}
====
