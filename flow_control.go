package main
import(
       "fmt"
)
func main() {
/*
            fmt.Print("Enter your age: ")
            var age int
            fmt.Scanf("%d", &age)
*/
       //if boolean_expression{
         //logic or statement here
        //}
      /*
        if age < 3 { // 0 to 2
                fmt.Println("infant")
}else if age > 2 && age < 13 { // 3 to 12
   fmt.Println("children")
}else if age>12 && age <= 19 {
  fmt.Println("teen age")
}else{
    fmt.Println("adult")
} 
*/

//fixed vale
/*
 switch age{
 case 2:
       fmt.Println("infant")
       fallthrough

case 3,4,5,6,7,8,9,10,11,12:
   fmt.Println("children")

case 13,14,15,16,17,18,19:
  fmt.Println("teen age")

default:
        fmt.Println("adult")
}
*/
//fmt.Printl(age)

            //for loop
    //1,2,3,4,5,6,7,8,9
    //i++ == i=i+1
 /*   
for i:=1; i<=9; i++ {
fmt.Println(i)
}
*/
  //array string literals
/*  
    students:= []string{"Asgor","Mainul","Aornob"}

for i, std := range students {
      fmt.Println(i, std)
}
*/

i:=0
for i<10 {
   fmt.Println(i,"hello")
 i++
}
}
