// database/factories/monitor.go
package factories

import (
	"fmt"

	"go.laravel.com/factory"

	"app/models"
)

var Monitor = factory.New(func(fake *factory.Faker) models.Monitor {
	slug := fake.Unique().Word()
	return models.Monitor{
		Name:            fmt.Sprintf("%s service", slug),
		URL:             fmt.Sprintf("https://%s.flaviocopes.com/health", slug),
		IntervalSeconds: 60,
		Status:          models.MonitorUp,
	}
})

func MonitorDown(_ *factory.Faker, m *models.Monitor) {
	m.Status = models.MonitorDown
}

func MonitorPaused(_ *factory.Faker, m *models.Monitor) {
	m.Status = models.MonitorPaused
}