package config

import (
	"net/http"
	"p004/internal/transport/http/handlers"

	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterRoutes(mux *http.ServeMux, pool *pgxpool.Pool) {
	driverHandler := GetDriverHandler(pool)
	inspectorHandler := GetInspectorHandler(pool)
	RegistryHandler := GetRegistryHandler(pool)
	healthHandler := handlers.NewHealthHandler()

	// ++++++++++++++++++++Для водителя++++++++++++++++++++
	mux.HandleFunc("/api/driver-violations/get", driverHandler.GetViolations)
	mux.HandleFunc("/api/driver-accidents/get", driverHandler.GetDriverAccidents)
	mux.HandleFunc("/api/driver-licenses/get", driverHandler.GetDriverLicenses)
	mux.HandleFunc("/api/driver-vehicles/get", driverHandler.GetDriverVehicles)

	// ++++++++++++++++++++Для инспектора++++++++++++++++++++
	mux.HandleFunc("/api/violation/add", inspectorHandler.AddViolation)
	mux.HandleFunc("/api/violation/delete", inspectorHandler.DeleteViolation)       // Новая (не реализована)
	mux.HandleFunc("/api/violation/update", inspectorHandler.UpdateViolation)       // Новая (не реализована)
	mux.HandleFunc("/api/inspector-violations/get", inspectorHandler.GetViolations) // Новая (не реализована)

	mux.HandleFunc("/api/accident/add", inspectorHandler.AddAccident)
	mux.HandleFunc("/api/accident/update", inspectorHandler.UpdateAccident)             // Новая (не реализована)
	mux.HandleFunc("/api/accident/delete", inspectorHandler.DeleteAccident)             // Новая (не реализована)
	mux.HandleFunc("/api/accidents/get", inspectorHandler.GetAccidents)                 // Новая (не реализована)
	mux.HandleFunc("/api/accidents/get-participants", inspectorHandler.GetParticipants) // Новая (не реализована)
	mux.HandleFunc("/api/accidents/get-diagram", inspectorHandler.GetDiagram)           // Новая (не реализована)

	mux.HandleFunc("/api/diagram/add", inspectorHandler.AddDiagram)
	mux.HandleFunc("/api/diagram/update", inspectorHandler.UpdateDiagram) // Новая (не реализована)
	mux.HandleFunc("/api/diagram/delete", inspectorHandler.DeleteDiagram) // Новая (не реализована)
	mux.HandleFunc("/api/diagrams/get", inspectorHandler.GetDiagrams)     // Новая (не реализована)

	mux.HandleFunc("/api/involvement/add", inspectorHandler.AddInvolvement)
	mux.HandleFunc("/api/involvement/update", inspectorHandler.UpdateInvolvement) // Новая (не реализована)
	mux.HandleFunc("/api/involvement/delete", inspectorHandler.DeleteInvolvement) // Новая (не реализована)
	mux.HandleFunc("/api/involvements/get", inspectorHandler.GetInvolvements)     // Новая (не реализована)

	// ++++++++++++++++++++Для сотрудника регистрационного отдела++++++++++++++++++++
	mux.HandleFunc("/api/driver/add", RegistryHandler.AddDriver)
	mux.HandleFunc("/api/driver/update", RegistryHandler.UpdateDriver) // Новая (не реализована)
	mux.HandleFunc("/api/driver/delete", RegistryHandler.DeleteDriver) // Новая (не реализована)
	mux.HandleFunc("/api/drivers/get", RegistryHandler.GetDrivers)     // Новая (не реализована)

	mux.HandleFunc("/api/vehicle/add", RegistryHandler.AddVehicle)
	mux.HandleFunc("/api/vehicle/update", RegistryHandler.UpdateVehicle) // Новая (не реализована)
	mux.HandleFunc("/api/vehicle/delete", RegistryHandler.DeleteVehicle) // Новая (не реализована)
	mux.HandleFunc("/api/vehicles/get", RegistryHandler.GetVehicles)     // Новая (не реализована)

	mux.HandleFunc("/api/license/add", RegistryHandler.AddLicense)
	mux.HandleFunc("/api/license/update", RegistryHandler.UpdateLicense) // Новая (не реализована)
	mux.HandleFunc("/api/license/delete", RegistryHandler.DeleteLicense) // Новая (не реализована)
	mux.HandleFunc("/api/licenses/get", RegistryHandler.GetLicenses)     // Новая (не реализована)

	mux.HandleFunc("/api/driving/add", RegistryHandler.AddDriving)
	mux.HandleFunc("/api/drivings/get", RegistryHandler.GetDrivings) // Новая (не реализована и не утверждена для GUI)

	mux.Handle("/health", healthHandler)
}
