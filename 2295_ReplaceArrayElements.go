//NOTE: Constraints imply that there will not be duplicates.

func arrayChange(nums []int, operations [][]int) []int {
    get_idx := make(map[int]int)
    for i, val := range nums {
        get_idx[val] = i
    }
    for _,q := range operations {
        src := q[0]
        dst := q[1]
        j := get_idx[src]
        nums[j] = dst
        get_idx[dst] = j
        delete(get_idx,src)
    }
    return nums
}
