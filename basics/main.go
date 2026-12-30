package main
import "fmt"
func main(){
	var marks int
	fmt.Print("Enter your marks: ")
	fmt.Scan(&marks)

	if marks>=90{
		fmt.Println("A grade")
	}else if marks >=70 && marks<=89{
		fmt.Println("B grade")

	}else if marks>=60 && marks<=69{
		fmt.Println("C grade")
	}else {
		fmt.Println("Fail")
	}

}