package main

import (
	"fmt"
	wpress "github.com/fifthsegment/Wpress-Extractor/inc"
	"os"
)

func main() {
	fmt.Printf("Wpress Extracter.\n")

	if ( len(os.Args) == 2 ){
		pathTofile := os.Args[1]
		fmt.Println(pathTofile);
		archiver, err := wpress.NewReader(pathTofile)
		if err != nil {
			fmt.Println("Error = ", err)
			os.Exit(1)
		}
		_ , err = archiver.Extract();
		if (err!=nil){
			fmt.Println("Error = ");
			fmt.Println(err);
			os.Exit(1)
		}else{
			fmt.Println("All done!");
		}

		
		// fmt.Println("total files = ", i, " files read = ", x);
	}else{
		fmt.Println("Inorder to run the extractor please provide the path to the .wpress file as the first argument.");
	}
	
	// wpress.Init(archiver);


}
