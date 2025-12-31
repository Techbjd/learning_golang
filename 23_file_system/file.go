package main

import (
	// "fmt"

	// "bufio"
	"os"
)

func main() {
// 	f, err := os.Open("example.txt")
// 	if err !=nil {
// 		panic(err)
// 	}
// 	fileInfo,err :=f.Stat()
// if err !=nil {
// 		panic(err)
// 	}

// fmt.Println("file name:",fileInfo.Name())
// fmt.Println("file is folder:",fileInfo.IsDir())
// fmt.Println("file size:",fileInfo.Size())
// fmt.Println("file permisssion:",fileInfo.Mode())
// fmt.Println("file modified at:",fileInfo.ModTime())

// f,err :=os.Open("example.txt")
// if err != nil{
// 	panic(err)
// }
// defer f.Close()


// buf :=make([]byte,50)

// d,err :=f.Read(buf)
// if err != nil{
// 	panic(err)
// }

// for i:=0 ;i<len(buf);i++{
// println("data",d,string(buf[i]))
// }


// f,err :=os.ReadFile("example.txt")
// if err !=nil {
// panic(err)
// }

// fmt.Println(string(f))


////read folders

// dir,err :=os.Open("../")
// if err != nil {
// 	panic(err)
// }

// defer dir.Close()

// fileInfo,err :=dir.ReadDir(-1)

// for _,fi :=range fileInfo{
// 	fmt.Println(fi.Name())
// }

//crete a file 

// f,err :=os.Create("example2.txt")
// if err !=nil{
// 	panic(err)
// }
// defer f.Close()

// f.WriteString("hi go")
// f.WriteString("nice golang language")

// bytes  :=[]byte("hello Golang anything")

// f.Write(bytes)



// source,err :=os.Create("example2.txt")
// if err !=nil{
// 	panic(err)
// }
// defer source.Close()

// destFile,err := os.Create("example2.txt")

// if err !=nil{
// 	panic(err)
// }
// defer destFile.Close()

// reader :=bufio.NewReader(source)

// writer :=bufio.NewWriter(destFile)

// //now pipe it
// for {
// 	b,err := reader.ReadByte()
// 	if err !=nil {
// 		if err.Error( )  !="EOF" {
// 			panic(err)

// 		}
// 	break
// }
// e:=writer.WriteByte(b)
// if e !=nil {
// 	panic(e)	

// }
// }
// writer.Flush()
// fmt.Println("file copied successfully")


//delete a file

source,err :=os.Create("example2.txt")
if err !=nil{
	panic(err)
}
defer source.Close()

err =os.Remove("example2.txt")
if err !=nil{
	panic(err)

}
println("file deleted sucessfully")
}