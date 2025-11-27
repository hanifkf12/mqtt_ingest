package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"mqtt_ingest/internal/application/services"
	"mqtt_ingest/internal/config"
	"mqtt_ingest/internal/infrastructure/database"
	"mqtt_ingest/internal/infrastructure/logging"
	"mqtt_ingest/internal/infrastructure/mqtt"
	"mqtt_ingest/internal/infrastructure/tracing"
)

var (
	cfgFile string
	verbose bool
)

var rootCmd = &cobra.Command{
	Use:   "mqtt-ingest",
	Short: "MQTT IoT Sensor Data Ingestion Service",
	Long: `A clean architecture service for ingesting IoT sensor data via MQTT
and storing it in TimescaleDB with proper logging and tracing.`,
}

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the MQTT ingestion service",
	Long:  `Start the MQTT ingestion service to begin collecting sensor data`,
	RunE:  runStart,
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("MQTT Ingest Service v1.0.0")
	},
}

func init() {
	cobra.OnInitialize(initConfig)

	// Global flags
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is .env)")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")

	// Add subcommands
	rootCmd.AddCommand(startCmd)
	rootCmd.AddCommand(versionCmd)
}

func initConfig() {
	// Config initialization will be handled in runStart
}

func runStart(cmd *cobra.Command, args []string) error {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	// Initialize logger
	logLevel := cfg.Logging.Level
	if verbose {
		logLevel = "debug"
	}
	logger := logging.NewLogger(logLevel, cfg.Logging.Format, cfg.Logging.Output)
	logger.Info("Starting MQTT Ingestion Service")

	// Initialize tracer
	tracer, err := tracing.NewTracer(cfg.Tracing.ServiceName, cfg.Tracing.JaegerURL, cfg.Tracing.Enabled)
	if err != nil {
		return fmt.Errorf("failed to initialize tracer: %w", err)
	}
	defer tracer.Shutdown(context.Background())

	// Initialize database
	dbConnString := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.DBName,
		cfg.Database.SSLMode,
	)

	db, err := database.NewTimescaleDB(dbConnString, logger)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer db.Close()

	// Create database tables
	ctx := context.Background()
	if err := db.CreateTables(ctx); err != nil {
		return fmt.Errorf("failed to create database tables: %w", err)
	}

	// Initialize repositories
	sensorRepo := database.NewSensorDataRepository(db)
	deviceRepo := database.NewDeviceRepository(db)

	// Initialize MQTT components
	mqttConfig := mqtt.MQTTConfig{
		Broker:   cfg.MQTT.Broker,
		ClientID: cfg.MQTT.ClientID,
		Username: cfg.MQTT.Username,
		Password: cfg.MQTT.Password,
		QoS:      cfg.MQTT.QoS,
		Retained: cfg.MQTT.Retained,
		Topics:   cfg.MQTT.Topics,
	}

	mqttClient := mqtt.NewMQTTClient(mqttConfig, logger)
	sensorParser := mqtt.NewSensorDataParser()

	// Initialize services
	sensorService := services.NewSensorDataService(sensorRepo, deviceRepo, sensorParser, tracer.Tracer())
	mqttService := services.NewMQTTService(mqttClient, sensorService, tracer.Tracer(), logger.Logger)

	// Connect to MQTT broker
	if err := mqttClient.Connect(ctx); err != nil {
		return fmt.Errorf("failed to connect to MQTT broker: %w", err)
	}

	// Start MQTT service
	if err := mqttService.Start(ctx); err != nil {
		return fmt.Errorf("failed to start MQTT service: %w", err)
	}

	logger.Info("MQTT Ingestion Service started successfully")

	// Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Wait for shutdown signal
	<-sigChan
	logger.Info("Shutting down MQTT Ingestion Service...")

	// Graceful shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := mqttService.Stop(shutdownCtx); err != nil {
		logger.Errorf("Error during MQTT service shutdown: %v", err)
	}

	logger.Info("MQTT Ingestion Service stopped")
	return nil
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func Main() {
	main()
}
