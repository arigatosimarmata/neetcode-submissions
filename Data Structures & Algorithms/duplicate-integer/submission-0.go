func hasDuplicate(nums []int) bool {
	if len(nums)<2{
		return false
	}

	for i:= 0; i<len(nums) ; i++{
		// fmt.Println("test-",nums[i])
		for j:=i+1; j<len(nums);j++{
			if nums[i]>nums[j]{
				nums[i], nums[j]=nums[j], nums[i]
			}
		}
	}

	for i:=1 ; i<len(nums); i++{
		if nums[i] == nums[i-1]{
			return true
		}
	}

	return false
}

