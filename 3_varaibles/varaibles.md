Zero vs Nil
===================================
Type	  Zero Value   Is Nil?
===================================
int	        0	         ❌
bool	    false	     ❌
string	    ""	         ❌
pointer	    nil	         ✅
slice	    nil	         ✅
map	        nil	         ✅
chan	    nil	         ✅
interface	nil	         ✅
====================================

var x Type → zero value (nil / default)
x := Type{} → empty value (initialized)

--------------------------------------------------
| Concept | Meaning                              |
| ------- | ------------------------------------ |
| `nil`   | Not initialized, no memory allocated |
| empty   | Initialized, but contains no data    |
--------------------------------------------------

Interview One-Line Definitions
=======================================================================================
Zero value => Default value assigned automatically by Go when value type variable is declared but NOT initialized.

nil => Represents absence of value for reference types varaibles.
OR => nil = absence / no value / not initialized memory reference

empty => Initialized but contains no data (length = 0).
OR => Empty means: variable is initialized but contains no elements / blank value

Practical Rules (Senior Level)
    1. Use nil slice when no allocation needed.
    2. Use empty slice when JSON should return [] not null.
    3. Never write to nil map.
    4. Nil channel = intentional block pattern in select.
    5. Always check interface nil carefully.


Type	    ZeroValue	    Nil?	    Empty?	    Example
=============================================================
int	             0	         No	          N/A	    var i int
string	    "" (empty)	     No	          Yes	    var s string
bool	        false	     No	          N/A	    var b bool
pointer	        nil	         Yes	      N/A	    var p *int
slice	        nil	         Yes	      len=0	    var s []int
map	            nil	         Yes	      len=0	    var m map[string]int
channel	        nil	         Yes	      N/A	    var ch chan int
interface	    nil	         Yes	      N/A	    var iface interface{}
function	    nil	         Yes	      N/A	    var fn func()
struct	  field zero values	 No	    field-dependent	var s struct{}
array	element zero values	 No	          N/A	    var arr [3]int


Summary
1. Zero Value: Default value assigned by Go when no value is given
2. Nil: Zero value for pointers, interfaces, maps, slices, channels, and functions
3. Empty: Container exists but has no elements (applies to strings, slices, maps)

Key Rules:
1. Always check for nil before using pointers, maps, or channels
2. Use len() to check if slices/maps are empty
3. Nil and empty are different - a nil slice is empty, but an empty slice isn't necessarily nil
4. Only nil maps cause panics on write, reads from nil maps return zero values safely


nil slice   → append works
nil map     → must use make()
nil channel → blocks forever


Behavior Comparison between nil slice , nil map and nil channel:

================================================================
Operation	   Nil Slice	     Nil Map	        Nil Channel
================================================================
len()	        0	              0	                ❌
append	        ✅works	         ❌	              ❌
read	        ❌index panic	 ✅ zero value	  blocks
write	        ❌index panic	 ❌ panic	      blocks
range	        ✅	             ✅	              blocks


nil slice   → append works
nil map     → must use make()
nil channel → blocks forever