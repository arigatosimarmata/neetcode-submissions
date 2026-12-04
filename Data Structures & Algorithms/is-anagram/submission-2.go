func isAnagram(s string, t string) bool {
	if len(s) != len(t){
		return false
	}

	maprune := make(map[rune]int)
	for _, ch:= range s{
		maprune[ch]++
	}

	// fmt.Printf("%v",maprune)

	for _, ch:= range t{
		maprune[ch]--
		if maprune[ch]<0{
			return false
		}
	}

	return true
}
