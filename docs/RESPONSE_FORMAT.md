# Response Format Examples

## Success Response

```json
{
    "data": {
        "message": "Welcome to Prompt Generation API",
        "version": "1.0.0"
    },
    "message_en": "Success",
    "message_id": "Sukses",
    "response_code": "RC000",
    "status": true,
    "title_en": "Success",
    "title_id": "Sukses"
}
```

## Error Response

```json
{
    "data": null,
    "message_en": "Invalid request",
    "message_id": "Request tidak valid",
    "response_code": "RC400",
    "status": false,
    "title_en": "Error",
    "title_id": "Kesalahan"
}
```

## Paginated Response

```json
{
    "data": [...],
    "message_en": "Success",
    "message_id": "Sukses",
    "response_code": "RC000",
    "status": true,
    "title_en": "Success",
    "title_id": "Sukses",
    "meta": {
        "current_page": 1,
        "total_pages": 10,
        "total_items": 100,
        "per_page": 10
    }
}
```

## Response Codes

| Code  | Description | Title EN | Title ID | Message EN | Message ID |
|-------|-------------|----------|----------|------------|------------|
| RC000 | Success | Success | Sukses | Success | Sukses |
| RC001 | Created | Success | Sukses | Data created successfully | Data berhasil dibuat |
| RC002 | Updated | Success | Sukses | Data updated successfully | Data berhasil diperbarui |
| RC003 | Deleted | Success | Sukses | Data deleted successfully | Data berhasil dihapus |
| RC400 | Bad Request | Error | Kesalahan | Invalid request | Request tidak valid |
| RC401 | Unauthorized | Error | Kesalahan | Unauthorized | Tidak terautentikasi |
| RC403 | Forbidden | Error | Kesalahan | Forbidden | Akses ditolak |
| RC404 | Not Found | Error | Kesalahan | Data not found | Data tidak ditemukan |
| RC409 | Conflict | Error | Kesalahan | Data already exists | Data sudah ada |
| RC422 | Unprocessable Entity | Error | Kesalahan | Unprocessable entity | Data tidak dapat diproses |
| RC429 | Too Many Requests | Error | Kesalahan | Too many requests | Terlalu banyak request |
| RC500 | Internal Server Error | Error | Kesalahan | Internal server error | Terjadi kesalahan pada server |
| RC503 | Service Unavailable | Error | Kesalahan | Service unavailable | Layanan tidak tersedia |

## Usage in Handlers

```go
import "prompt-generation-api/pkg/response"

// Success response
response.Success(c, data)

// Created response
response.Created(c, data)

// Updated response
response.Updated(c, data)

// Deleted response
response.Deleted(c)

// Error responses
response.BadRequest(c)
response.BadRequest(c, "Custom message EN", "Custom message ID")
response.NotFound(c)
response.InternalServerError(c)

// Paginated response
response.Paginated(c, data, response.PaginationMeta{
    CurrentPage: 1,
    TotalPages: 10,
    TotalItems: 100,
    PerPage: 10,
})

// Custom response
response.Custom(c, 200, "RC000", data, "Custom EN", "Custom ID")
```
