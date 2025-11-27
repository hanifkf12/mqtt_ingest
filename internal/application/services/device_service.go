package services

import (
	"context"
	"time"

	"mqtt_ingest/internal/domain/entities"
	"mqtt_ingest/internal/domain/repositories"
	"go.opentelemetry.io/otel/trace"
)

type DeviceService struct {
	deviceRepo repositories.DeviceRepository
	tracer     trace.Tracer
}

func NewDeviceService(
	deviceRepo repositories.DeviceRepository,
	tracer trace.Tracer,
) *DeviceService {
	return &DeviceService{
		deviceRepo: deviceRepo,
		tracer:     tracer,
	}
}

func (d *DeviceService) GetDevice(ctx context.Context, id string) (*entities.Device, error) {
	ctx, span := d.tracer.Start(ctx, "DeviceService.GetDevice")
	defer span.End()

	return d.deviceRepo.FindByID(ctx, id)
}

func (d *DeviceService) GetAllDevices(ctx context.Context, limit, offset int) ([]*entities.Device, error) {
	ctx, span := d.tracer.Start(ctx, "DeviceService.GetAllDevices")
	defer span.End()

	return d.deviceRepo.FindAll(ctx, limit, offset)
}

func (d *DeviceService) CreateDevice(ctx context.Context, device *entities.Device) error {
	ctx, span := d.tracer.Start(ctx, "DeviceService.CreateDevice")
	defer span.End()

	device.CreatedAt = time.Now()
	device.UpdatedAt = time.Now()
	device.LastSeen = time.Now()

	if device.Status == "" {
		device.Status = entities.DeviceStatusActive
	}

	return d.deviceRepo.Store(ctx, device)
}

func (d *DeviceService) UpdateDeviceStatus(ctx context.Context, id string, status entities.DeviceStatus) error {
	ctx, span := d.tracer.Start(ctx, "DeviceService.UpdateDeviceStatus")
	defer span.End()

	return d.deviceRepo.UpdateStatus(ctx, id, status)
}

func (d *DeviceService) UpdateDeviceLastSeen(ctx context.Context, id string) error {
	ctx, span := d.tracer.Start(ctx, "DeviceService.UpdateDeviceLastSeen")
	defer span.End()

	return d.deviceRepo.UpdateLastSeen(ctx, id, time.Now())
}
