head<->Tail

head.next = Tail
tail.prev = head

h 1 t
h<->2<->1<->t

2->tail
h<-2->tail
h<-2<->tail

h<->2<->t
h<->t


node.next = l.head.next
node.prev = l.head
l.head.next.prev = node
l.head.next = node



h<->2<->1<->t
h<->2<->1<>t
h<->2->t
h<->2<->t

node.prev.next = node.next
node.next.prev = node.prev