package main

import "fmt"

func main(){

var name string
var age int
var weight float64
var height float64

fmt.Println("name khod ra vared konid")
fmt.Scanln(&name)

fmt.Println("sene khod ra vareed konid")
fmt.Scanln(&age)

fmt.Println("vazne khod ra varreed konid")
fmt.Scanln(&weight)

fmt.Println("ghade khod ra vared konid")
fmt.Scanln(&height)

height=height/100

bmi:=weight/(height*height)

fmt.Println(bmi)

if bmi<18.5{fmt.Println("kambode vazn")
}else if bmi>= 18.5 && bmi<24.9{fmt.Println("vazn normal")
}else if bmi>=24.9{fmt.Println("ezafe vazn")}







}