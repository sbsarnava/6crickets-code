package main

// Suppose we want to construct a versatile software camera by combining many inflexible hardware cameras.
// Each hardware camera works well for a particular range of subject distances and for a particular range of light levels.
// The software camera will measure the light level and subject distance of each shot and choose an appropriate hardware camera to capture it.
// There are many hardware cameras on the market, and we are considering various proposals for which ones to include in our design.
// Write a function that takes the desired characteristics of the software camera
// (range of subject distances and range of light levels that it should support) and a list of hardware cameras with their respective characteristics, and tests whether that set of hardware cameras will suffice.
// Feel free to write your solution in any programming language you prefer.
//  The purpose of this problem is to test your analytical skills, please do not build user interface for general problem.
//  Do not use any third party library or framework. Provide your code in a single file if possible.

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Camera struct {
	name            string
	minViewDistance int
	maxViewDistance int
	minLightLevel   int
	maxLightLevel   int
}

type subject struct {
	viewDistance int
	lightLevel   int
}

func main() {
	var mainMenuInput int

	var minViewDistance, maxViewDistance, minLightLevel,
		maxLightLevel, viewDistance, lightLevel int
	var name string

	fmt.Println("Enter your choice on the keyboard")

	var cameras []Camera

	scanner := bufio.NewScanner(os.Stdin)

	for true {
		fmt.Println("1. Add Camera 2. Get appropriate Camera 3. Display All Cameras 4. Exit")
		_, err := fmt.Scanln(&mainMenuInput)

		if err != nil {
			fmt.Println("Please enter a valid input.")
			continue
		}
		switch mainMenuInput {
		case 1:
			fmt.Println("Enter the name of the camera: ")
			if scanner.Scan() {
				name = strings.TrimSpace(scanner.Text())
			}
			if name == "" {
				fmt.Println("Please enter a valid input.")
				break
			}

			fmt.Println("Enter the minimum view distance that the camera supports: ")
			_, err = fmt.Scanln(&minViewDistance)
			if err != nil {
				fmt.Println("Please enter a valid input.")
				break
			}
			fmt.Println("Enter the maximum view distance that the camera supports: ")
			_, err = fmt.Scanln(&maxViewDistance)
			if err != nil {
				fmt.Println("Please enter a valid input.")
				break
			}

			fmt.Println("Enter the minimum light level that the camera supports: ")
			_, err = fmt.Scanln(&minLightLevel)
			if err != nil {
				fmt.Println("Please enter a valid input.")
				break
			}
			fmt.Println("Enter the maximum light level that the camera supports: ")
			_, err = fmt.Scanln(&maxLightLevel)
			if err != nil {
				fmt.Println("Please enter a valid input.")
				break
			}
			cameras = append(cameras, Camera{name, minViewDistance, maxViewDistance, minLightLevel, maxLightLevel})
			fmt.Println("Successfully added the camera")
		case 2:
			if len(cameras) == 0 {
				fmt.Println("No Cameras added.")
				break
			}
			fmt.Println("Enter the view distance of the subject: ")
			_, err := fmt.Scanln(&viewDistance)
			if err != nil {
				fmt.Println("Please enter a valid input.")
				break
			}
			fmt.Println("Enter the light level of the subject: ")
			_, err = fmt.Scanln(&lightLevel)
			if err != nil {
				fmt.Println("Please enter a valid input.")
				break
			}
			// Find the appropriate camera
			var filteredCameras []Camera
			for _, camera := range cameras {
				if camera.minViewDistance <= viewDistance && camera.maxViewDistance >= viewDistance && lightLevel <= camera.maxLightLevel && lightLevel >= camera.minLightLevel {
					filteredCameras = append(filteredCameras, camera)
				}
			}
			if len(filteredCameras) == 0 {
				fmt.Println("No Cameras found for the said description of the subject")
			} else {
				fmt.Printf("Appropriate Cameras: ")
				fmt.Println(filteredCameras)
			}
		case 3:
			if len(cameras) == 0 {
				fmt.Println("No Cameras added.")
			} else {
				fmt.Println(cameras)
			}
		case 4:
			os.Exit(0)
		default:
			fmt.Println("Wrong choice !")
		}
	}
}
