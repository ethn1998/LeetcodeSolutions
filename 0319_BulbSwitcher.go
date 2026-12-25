/*
IDEA: A bulb is only on in the end if its index is a perfect square.
So count number of perfect squares <= n. i.e. answer is floor(sqrt(n))
Use binary search.
*/

func bulbSwitch(n int) int {
    l := 0
    r := n
    for l < r {
        m := l + (r - l + 1) / 2
        //fmt.Println(l,m,r) //DEBUG
        if m * m == n {
            return m
        } else if m * m < n {
            l = m
        } else {
            r = m - 1
        }
        
    }
    return l
}
