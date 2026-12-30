
type myTrie struct {
    kids []*myTrie
    count int
}

func newTrie() *myTrie {
    kids := make([]*myTrie,26)
    return &myTrie{kids,0}
}

func kthDistinct(arr []string, k int) string {
    root := newTrie()
    for _,word := range arr {
        this := root
        for _,char := range word {
            i := int(char - 'a')
            if this.kids[i] == nil {
                this.kids[i] = newTrie()
            }
            this = this.kids[i]
        }
        this.count++
    }
    for _,word := range arr {
        this := root
        for _,char := range word {
            i := int(char - 'a')
            /*
            if this.kids[i] == nil {
                this.kids[i] = newTrie()
            }
            */
            this = this.kids[i]
        }
        if this.count == 1 {
            k--
        }
        if k == 0 {
            return word
        }
    }
    return ""
}
