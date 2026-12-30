package main 
import "fmt"
func main(){
	var day int
	fmt.Print("ENger any day num:")
	fmt.Scan(&day)

	switch day{
	case 1:
		fmt.Println("Monday")
	
	case 2:
		fmt.Println("tues")
	
	case 3:
		fmt.Println("wed")
	
	case 4:
		fmt.Println("thurs")
	
	case 5:
		fmt.Println("fri")
	
	case 6:
		fmt.Println("sat")

	
	case 7:
		fmt.Println("sun")
	default:
		fmt.Println("Invalid day")

	}
	


}