package cmd

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
	"github.com/yz4230/uec-syllabus-mcp/pkg/syllabus"
	"github.com/yz4230/uec-syllabus-mcp/pkg/tools"
)

var serveFlags struct {
	port  int
	stdin bool
	http  bool
}

type serveMode string

const (
	serveModeHTTP   serveMode = "http"
	serveModeStdin  serveMode = "stdin"
	defaultHTTPPort           = 8080
	portEnvName               = "PORT"
)

func newMCPServer() (*mcp.Server, error) {
	config, err := syllabus.LoadConfig()
	if err != nil {
		return nil, err
	}
	server := mcp.NewServer(&mcp.Implementation{Title: "UEC Syllabus MCP Server", Name: "uec-syllabus-mcp-server", Version: "0.1.0"}, nil)
	tools.Register(server, syllabus.NewClient(config, nil))
	return server, nil
}

func chooseServeMode(stdin, httpMode bool) (serveMode, error) {
	if stdin && httpMode {
		return "", fmt.Errorf("use either --stdin or --http, not both")
	}
	if stdin {
		return serveModeStdin, nil
	}
	return serveModeHTTP, nil
}

func validateHTTPPort(port int) error {
	if port < 1 || port > 65535 {
		return fmt.Errorf("port must be a number between 1 and 65535, got %d", port)
	}
	return nil
}

func resolveHTTPPort(port int) (int, error) {
	portText := os.Getenv(portEnvName)
	if portText == "" {
		return port, validateHTTPPort(port)
	}
	envPort, err := strconv.Atoi(portText)
	if err != nil || validateHTTPPort(envPort) != nil {
		return 0, fmt.Errorf("%s must be a port number between 1 and 65535, got %q", portEnvName, portText)
	}
	return envPort, nil
}

func runMCPHTTP(ctx context.Context, server *mcp.Server, port int) error {
	// Stateless is required to negotiate protocol 2026-07-28, which
	// clients such as ChatGPT use exclusively. No tool relies on a session.
	handler, err := withAuth(mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server },
		&mcp.StreamableHTTPOptions{Stateless: true}))
	if err != nil {
		return err
	}
	httpServer := &http.Server{Addr: fmt.Sprintf(":%d", port), Handler: handler, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			slog.Warn("Failed to shut down MCP HTTP server", "error", err)
		}
	}()
	slog.Info("Starting MCP HTTP server", "port", port)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

var serveCmd = &cobra.Command{
	Use: "serve", Short: "Serve the UEC Syllabus MCP server",
	RunE: func(cmd *cobra.Command, _ []string) error {
		mode, err := chooseServeMode(serveFlags.stdin, serveFlags.http)
		if err != nil {
			return err
		}
		server, err := newMCPServer()
		if err != nil {
			return err
		}
		if mode == serveModeStdin {
			slog.Info("Starting MCP stdio server")
			return server.Run(cmd.Context(), &mcp.StdioTransport{})
		}
		port, err := resolveHTTPPort(serveFlags.port)
		if err != nil {
			return err
		}
		return runMCPHTTP(cmd.Context(), server, port)
	},
}

func init() {
	rootCmd.AddCommand(serveCmd)
	serveCmd.Flags().BoolVar(&serveFlags.stdin, "stdin", false, "Serve MCP over stdin/stdout")
	serveCmd.Flags().BoolVar(&serveFlags.http, "http", false, "Serve MCP over streamable HTTP (default)")
	serveCmd.Flags().IntVarP(&serveFlags.port, "port", "p", defaultHTTPPort, "Port to listen on in HTTP mode")
}
