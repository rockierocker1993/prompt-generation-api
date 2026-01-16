package constants

// Response codes
const (
	// Success codes
	RC000 = "RC000" // Success
	RC001 = "RC001" // Created
	RC002 = "RC002" // Updated
	RC003 = "RC003" // Deleted

	// Client error codes (4xx)
	RC400 = "RC400" // Bad Request
	RC401 = "RC401" // Unauthorized
	RC403 = "RC403" // Forbidden
	RC404 = "RC404" // Not Found
	RC409 = "RC409" // Conflict
	RC422 = "RC422" // Unprocessable Entity
	RC429 = "RC429" // Too Many Requests

	// Server error codes (5xx)
	RC500 = "RC500" // Internal Server Error
	RC503 = "RC503" // Service Unavailable
)

// Response messages
type ResponseMessage struct {
	TitleID   string
	TitleEN   string
	MessageID string
	MessageEN string
}

var ResponseMessages = map[string]ResponseMessage{
	RC000: {
		TitleID:   "Sukses",
		TitleEN:   "Success",
		MessageID: "Sukses",
		MessageEN: "Success",
	},
	RC001: {
		TitleID:   "Sukses",
		TitleEN:   "Success",
		MessageID: "Data berhasil dibuat",
		MessageEN: "Data created successfully",
	},
	RC002: {
		TitleID:   "Sukses",
		TitleEN:   "Success",
		MessageID: "Data berhasil diperbarui",
		MessageEN: "Data updated successfully",
	},
	RC003: {
		TitleID:   "Sukses",
		TitleEN:   "Success",
		MessageID: "Data berhasil dihapus",
		MessageEN: "Data deleted successfully",
	},
	RC400: {
		TitleID:   "Kesalahan",
		TitleEN:   "Error",
		MessageID: "Request tidak valid",
		MessageEN: "Invalid request",
	},
	RC401: {
		TitleID:   "Kesalahan",
		TitleEN:   "Error",
		MessageID: "Tidak terautentikasi",
		MessageEN: "Unauthorized",
	},
	RC403: {
		TitleID:   "Kesalahan",
		TitleEN:   "Error",
		MessageID: "Akses ditolak",
		MessageEN: "Forbidden",
	},
	RC404: {
		TitleID:   "Kesalahan",
		TitleEN:   "Error",
		MessageID: "Data tidak ditemukan",
		MessageEN: "Data not found",
	},
	RC409: {
		TitleID:   "Kesalahan",
		TitleEN:   "Error",
		MessageID: "Data sudah ada",
		MessageEN: "Data already exists",
	},
	RC422: {
		TitleID:   "Kesalahan",
		TitleEN:   "Error",
		MessageID: "Data tidak dapat diproses",
		MessageEN: "Unprocessable entity",
	},
	RC429: {
		TitleID:   "Kesalahan",
		TitleEN:   "Error",
		MessageID: "Terlalu banyak request",
		MessageEN: "Too many requests",
	},
	RC500: {
		TitleID:   "Kesalahan",
		TitleEN:   "Error",
		MessageID: "Terjadi kesalahan pada server",
		MessageEN: "Internal server error",
	},
	RC503: {
		TitleID:   "Kesalahan",
		TitleEN:   "Error",
		MessageID: "Layanan tidak tersedia",
		MessageEN: "Service unavailable",
	},
}
