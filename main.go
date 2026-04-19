// revise error handling as one of go's unique trait (errors are values to be passed, wrapped and inspected)
// errors.Is and errors.As are important to be able to handle errors esp when ctx comes into play because
// wrapping an error means losing the ability to directly check for sentinel value or assert types

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func fileChecker(name string) error {
	f, err := os.Open(name)
	// if err == os.ErrNotExist {
	// 	fmt.Printf("LOL")
	// 	return err
	// }

	//this wont work because os.Open does not return os.ErrNotExist directly, it returns a path err
	// Open should reject attempts to open names that do not satisfy
	// ValidPath(name), returning a *PathError with Err set to
	// ErrInvalid or ErrNotExist.

	if errors.Is(err, os.ErrNotExist) {
		fmt.Printf("That file does not exist")
	}

	//errors.Is unwraps the path error and finds the errnotexist iside

	f.Close()
	return nil
}

func loadConfig(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	//basic error handling , return err in if
	var cfg map[string]any
	if err := json.Unmarshal(data, &cfg); err != nil {
		return err
	}
	//initializer ; condition to scope the err in the if block, useful if function block does not have return any useful data as above
	return nil
}

func main() {

	fileChecker("not_exist.txt")

	err := loadConfig("config.json")

	var (
		pathErr   *fs.PathError
		syntaxErr *json.SyntaxError
	)

	if errors.As(err, &pathErr) {
		fmt.Printf("File not found: %s\n", pathErr.Path)
	} else if errors.As(err, &syntaxErr) {
		fmt.Printf("Bad JSON at byte offset: %d\n", syntaxErr.Offset)
	} else if err != nil {
		fmt.Printf("Unexpected error %v\n", err)

	}

}

//basic noob error handling
//errors.As
//errors.Is
//errors.AsType

//difference between %v and %w
// https://rednafi.com/go/to-wrap-or-not-to-wrap/ good read on error handling
