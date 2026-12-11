func maxArea(heights []int) int {
	size := len(heights)
	L := 0
	R := size-1
	//area = min(height[L], height[R]) * width ally howa al R-L
	//maxArea = 0 w da al output
	maxArea := 0
	for L < R{
		area := min(heights[L],heights[R]) * (R-L)
		if area > maxArea{
			maxArea = area
		}
		if heights[L] < heights[R] {
			L++
		}else{
			R--
		}

	}
	return maxArea

}
