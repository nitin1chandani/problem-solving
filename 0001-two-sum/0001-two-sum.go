
// array is given 
// I have to return indices or the elements in array form only 
// whose sum is equal to target
// there will be one solution atleast
// we can return in any order [a, b] or [b, a]
// array length can be 2 * 10 raise to 4

func twoSum(nums []int, target int) []int {
    for i := 0; i<len(nums)-1; i++{

            for j := i+1; j<len(nums); j++{
                if nums[i]+nums[j]==target{
                    return []int{i, j}
                }
            }
        
    }
    return []int{0, 0}
}