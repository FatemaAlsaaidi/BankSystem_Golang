package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"SimpleProject/internal/database"
	"SimpleProject/internal/server"
)

var port int

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Start the HTTP server",

	Run: func(cmd *cobra.Command, args []string) {
		if port == 0 {
			port = 8080
		}

		addr := fmt.Sprintf(":%d", port)

		//1. connect with database
		database.Connect()

		//2. create the HTTP server and pass the database connection to it
		e := server.New(database.DB)

		fmt.Println("Server is running on", addr)

		//3. run the server
		if err := e.Start(addr); err != nil {
			fmt.Println("Server stopped with error:", err)
		}
	},
}

func init() {
	rootCmd.AddCommand(serverCmd)

	serverCmd.Flags().IntVarP(&port, "port", "p", 0, "Port to listen on (default 8080)")
}
