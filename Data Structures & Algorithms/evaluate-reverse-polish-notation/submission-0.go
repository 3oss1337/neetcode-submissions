func evalRPN(tokens []string) int {
	stack := []int{}
	for _,tok := range tokens{
		switch tok {
			case "+","-","*","/":
			//first pop should be the second number, second pop is the first number, important for subtraction and division
			a := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			b := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			var result int
			switch tok{
				case "+":
				result = b+a
				case "-":
				result = b-a
				case "*":
				result = b*a
				case "/":
				result = b/a
			}
			stack=append(stack,result)
			default:
			n, _ := strconv.Atoi(tok)
			stack = append(stack, n)
		}
		

	}
	return stack[0]
}
