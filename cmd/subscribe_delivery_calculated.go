package cmd

import (
	"github.com/urfave/cli/v2"

	"github.com/Dopesonic/order-service/internal/app/builder"
)

func SubscribeDeliveryCalculated() *cli.Command {
	return &cli.Command{
		Name:            "subscribe-delivery-calculated",
		Aliases:         []string{"consume-delivery-calculated"},
		Usage:           "Запускает consumer топика order.delivery.calculated",
		Action:          cmdSubscribeDeliveryCalculated,
		HideHelpCommand: true,
	}
}

func cmdSubscribeDeliveryCalculated(cCtx *cli.Context) error {
	app := builder.NewBuilder(cCtx)
	app.BuildConfig()
	app.BuildMonitorOpenTelemetry()

	app.BuildRepoConnPostgres()
	app.BuildRepoOrder()

	app.BuildBrokerKafka()
	app.BuildBusOrderDeliveryCalculated()

	app.BuildServiceOrderDelivery()
	app.BuildHandlerOrderDelivery()
	app.BuildProcOrderDelivery()
	app.BuildProcHttpHealthOnly()

	app.Run()
	return nil
}
