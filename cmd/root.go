/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "gen_pres",
	Short: "generate new presentation from template",
	Long:  ``,
	// Uncomment the following line if your bare application
	// has an action associated with it:
	Run: func(cmd *cobra.Command, args []string) {
		genPres(numOfSlides, presName, presDirName)
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	// rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.gen_pres.yaml)")
	rootCmd.Flags().IntVarP(&numOfSlides, "slides", "s", 1, "generate new presentation with x numebr of slides")
	rootCmd.Flags().StringVarP(&presDirName, "dir-name", "d", "presentation", "presentation output directory")
	rootCmd.Flags().StringVarP(&presName, "name", "n", "my presentation", "give your presentation name")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

func genPres(numOfSlides int, name string, dirName string) {

	const output = "output.html"

	// slides counter
	slides := make([]int, numOfSlides)
	for i := 0; i < numOfSlides; i++ {
		slides[i] = i
	}

	// open template
	tmpl, err := template.ParseFiles("src/template.html")
	if err != nil {
		fmt.Println("failed to open template folder")
		log.Fatal(err)

	}

	// create output.html file

	// fl = file

	// lower
	lower := strings.ToLower(dirName)
	mkOutDir(lower)

	filePath := filepath.Join(lower, output)

	fl, erro := os.Create(filePath)
	if erro != nil {
		fmt.Println("failed to create output.html file")
		log.Fatal(erro)

	}
	defer fl.Close()

	// create data struct
	data := Data{
		Name:   name,
		Slides: numOfSlides,
	}

	// execute HTML template
	e := tmpl.Execute(fl, data)
	if e != nil {
		fmt.Println("HTML execution failed")
		log.Fatal(e)
	}

	println(numOfSlides)
	println(name)
}

func mkOutDir(name string) {
	err := os.Mkdir(name, 0755)
	if err != nil {
		panic(err)
	}
}

var (
	numOfSlides int
	presName    string
	presDirName string
)

type Data struct {
	Name   string
	Slides int
}
