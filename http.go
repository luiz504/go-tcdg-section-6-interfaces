package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

type LogWriter struct{}

func (LogWriter) Write(bs []byte) (n int, err error) {
	fmt.Println("LogWriter 🏵️:", string(bs))
	l := len(bs)
	fmt.Println("LogWriterLength 💥:", l)
	return l, nil
}

func runHttpExercise() {
	resp, err := http.Get("https://www.google.com")
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
	// // it fucks
	// body := make([]byte, 9999)
	// s, err := resp.Body.Read(body)
	// if err != nil {
	// 	fmt.Println("Error:", err)
	// 	os.Exit(1)
	// }

	// Apparently, the pure response is not enough to get the body
	// fmt.Println("Response:", resp)

	// prints the body on terminal,
	// First argument expects a io.Writer interface
	// Second argument expects a io.Reader interface
	// io.Copy(os.Stdout, resp.Body)

	lw := LogWriter{}
	// the Copy apparently implements some kind of chunking/ atm the lw.Write was called 3 times.
	io.Copy(lw, resp.Body)

}
