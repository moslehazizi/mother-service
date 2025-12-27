/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"context"
	"fmt"
	"log"
	"mother-service/config"
	"mother-service/internal/jobs"
	"mother-service/internal/provider"
	"mother-service/internal/repository/postgres"
	"mother-service/internal/usecase"

	"github.com/joho/godotenv"
	"github.com/segmentio/kafka-go"
	"github.com/spf13/cobra"
)

// jobsCmd represents the jobs command
var jobsCmd = &cobra.Command{
	Use:   "jobs",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		_ = godotenv.Load(envFile)

		cfg, err := config.LoadConfig()
		if err != nil {
			log.Fatal("could not load config:", err)

			return
		}

		ctx := context.Background()

		kafkaWriter := &kafka.Writer{
			Addr: kafka.TCP(fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)),
		}
		eventProducer := provider.NewKafkaEventProducer(kafkaWriter)
		defer kafkaWriter.Close()

		db, err := postgres.OpenConnection(ctx, cfg.Postgres)
		if err != nil {
			return
		}
		repository := postgres.NewFactorialRepository(db)

		factorialService := usecase.NewFactorialService(repository, eventProducer)

		kafkaReader := kafka.NewReader(kafka.ReaderConfig{
			Brokers:   []string{fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)},
			Topic:     cfg.Kafka.DatabaseTopic,
			Partition: 0,
			MaxBytes:  10e6, // 10MB
		})
		eventConsumer := provider.NewKafkaEventConsumer(kafkaReader)
		defer kafkaReader.Close()

		calculationConsumerJob := jobs.NewCalculationConsumerJob(factorialService, eventConsumer)
		factorialCha := make(chan []byte)
		calculationConsumerJob.RunCalculationConsumer(ctx, cfg.Kafka.DatabaseTopic, factorialCha)
	},
}

func init() {
	rootCmd.AddCommand(jobsCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// jobsCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// jobsCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
