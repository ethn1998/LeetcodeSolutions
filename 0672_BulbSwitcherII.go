/*
NOTE (Group theory??):
Operations self-invert.
Operation 2 + Operation 3 is equivalent to one use of Operation 1
-> 1 + 3 = 2, 1 + 2 = 3, 2 + 3 = 1
Possible combinations:
id, 1, 2, 3, 4, 14, 24, 34
Case n < 3: Button 4 becomes equivalent to button 3.
id, 1, 2, 3
*/

func flipLights(n int, presses int) int {
    if presses == 0 {
        return 1
    } else if presses == 1 {
        if n == 1 {
            return 2
        }
        if n == 2 {
            return 3
        }
        return 4
    } else if presses == 2 {
        if n == 1 {
            return 2
        }
        if n == 2 {
            return 4
        }
        return 7
    }
    if n == 1 {
        return 2
    }
    if n == 2 {
        return 4
    }
    return 8
}
