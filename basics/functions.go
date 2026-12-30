package main
import "fmt"
/*func greet(){   //declaration
	fmt.Println("Hello muskan")

}
func main(){
	greet()  //calling function
	greet()
}*/

/*func add(a int, b int) int{
	return a+b
}
func main(){
	result:=add(12, 30)
	fmt.Println(result)


}*/
/*func analyzeNumber(num int) string{
	if num%2==0{
		return "even"
	}else{
		return "odd"
	}
	
	

}

func main(){
	var num int
	fmt.Print("ENter any num: ")
	fmt.Scan(&num)
	
	fmt.Println(analyzeNumber(num))

}*/
func checkSign(num int) string{
	if num>0{
		return "pos"
	}else if num<0{
		return "neg"
	}else{
		return "zero"
	}


}
func displayResult(num int, result string){
	fmt.Println(num, result)
	
	

}
func main(){
	var num int
	fmt.Print("Enter any num: ")
	fmt.Scan(&num)
	result:=checkSign(num)
	displayResult(num, result)
	

}
