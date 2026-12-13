func hasDuplicate(nums []int) bool {
    mp := make(map[int]bool)
	for _ , val := range nums {
		if !mp[val]  {
			mp[val] = true
			continue
		}else{
			return true
		}
		return false
	}

	return false

}
