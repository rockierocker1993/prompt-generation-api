# API Documentation

## Base URL

```
http://localhost:8080/api/v1
```

## Response Format

All responses follow this format:

```json
{
    "data": {},
    "message_en": "Success",
    "message_id": "Sukses",
    "response_code": "RC000",
    "status": true,
    "title_en": "Success",
    "title_id": "Sukses"
}
```

## Endpoints

### Health & System

#### Health Check
```http
GET /health
```

#### Home
```http
GET /
```

#### Generate Prompt (Legacy)
```http
POST /generate-prompt
Content-Type: application/json

{
  "topic": "Machine Learning",
  "context": "Tutorial",
  "style": "Professional",
  "keywords": ["python", "AI"],
  "max_length": 500
}
```

---

### Prompts

#### Create Prompt
```http
POST /prompts
Content-Type: application/json

{
  "name": "Fantasy Character",
  "type": "IMAGE",
  "status": "ACTIVE",
  "description": "Generate fantasy character images"
}
```

#### Get All Prompts
```http
GET /prompts
```

#### Get Prompt By ID
```http
GET /prompts/:id
```

#### Update Prompt
```http
PUT /prompts/:id
Content-Type: application/json

{
  "name": "Updated Name",
  "type": "IMAGE",
  "status": "ACTIVE",
  "description": "Updated description"
}
```

#### Delete Prompt
```http
DELETE /prompts/:id
```

#### Get Active Prompts
```http
GET /prompts/active
```

#### Get Prompts By Type
```http
GET /prompts/type/:type
```

**Types**: IMAGE, VIDEO

---

### Prompt Versions

#### Create Version
```http
POST /versions
Content-Type: application/json

{
  "prompt_id": 1,
  "version": "1.0.0",
  "model": "SDXL",
  "is_active": true,
  "notes": "Initial version"
}
```

#### Get All Versions
```http
GET /versions
```

#### Get Version By ID
```http
GET /versions/:id
```

#### Get Versions By Prompt ID
```http
GET /versions/prompt/:promptId
```

#### Update Version
```http
PUT /versions/:id
```

#### Delete Version
```http
DELETE /versions/:id
```

#### Set Active Version
```http
PUT /versions/prompt/:promptId/active/:versionId
```

---

### Prompt Blocks

#### Create Block
```http
POST /blocks
Content-Type: application/json

{
  "prompt_version_id": 1,
  "type": "STYLE",
  "content": "photorealistic, highly detailed",
  "order": 1
}
```

#### Get All Blocks
```http
GET /blocks
```

#### Get Block By ID
```http
GET /blocks/:id
```

#### Get Blocks By Version ID
```http
GET /blocks/version/:versionId
```

#### Update Block
```http
PUT /blocks/:id
```

#### Delete Block
```http
DELETE /blocks/:id
```

#### Reorder Blocks
```http
PUT /blocks/version/:versionId/reorder
Content-Type: application/json

{
  "block_ids": [3, 1, 2]
}
```

---

### Tags

#### Create Tag
```http
POST /tags
Content-Type: application/json

{
  "prompt_id": 1,
  "tag": "fantasy"
}
```

#### Get All Tags
```http
GET /tags
```

#### Get Tag By ID
```http
GET /tags/:id
```

#### Update Tag
```http
PUT /tags/:id
```

#### Delete Tag
```http
DELETE /tags/:id
```

---

### Constraints

#### Create Constraint
```http
POST /constraints
Content-Type: application/json

{
  "prompt_version_id": 1,
  "type": "EXCLUDE",
  "value": "violence, gore"
}
```

#### Get All Constraints
```http
GET /constraints
```

#### Get Constraint By ID
```http
GET /constraints/:id
```

#### Update Constraint
```http
PUT /constraints/:id
```

#### Delete Constraint
```http
DELETE /constraints/:id
```

---

### Settings

#### Create Setting
```http
POST /settings
Content-Type: application/json

{
  "prompt_version_id": 1,
  "aspect_ratio": "16:9",
  "steps": 50,
  "guidance": 7.5,
  "seed": "12345",
  "resolution": "1024x1024"
}
```

#### Get All Settings
```http
GET /settings
```

#### Get Setting By ID
```http
GET /settings/:id
```

#### Update Setting
```http
PUT /settings/:id
```

#### Delete Setting
```http
DELETE /settings/:id
```

---

### Outputs

#### Create Output
```http
POST /outputs
Content-Type: application/json

{
  "prompt_version_id": 1,
  "output_url": "https://example.com/output.jpg",
  "output_type": "IMAGE"
}
```

**Output Types**: IMAGE, VIDEO

#### Get All Outputs
```http
GET /outputs
```

#### Get Output By ID
```http
GET /outputs/:id
```

#### Update Output
```http
PUT /outputs/:id
```

#### Delete Output
```http
DELETE /outputs/:id
```

---

### Evaluations

#### Create Evaluation
```http
POST /evaluations
Content-Type: application/json

{
  "prompt_output_id": 1,
  "style_consistency": 9,
  "detail_quality": 8,
  "emotion_accuracy": 7,
  "commercial_ready": true,
  "notes": "Good quality output"
}
```

**Scores**: 1-10

#### Get All Evaluations
```http
GET /evaluations
```

#### Get Evaluation By ID
```http
GET /evaluations/:id
```

#### Get Average Scores
```http
GET /evaluations/output/:outputId/scores
```

Response:
```json
{
  "data": {
    "style_consistency": 8.5,
    "detail_quality": 9.0,
    "emotion_accuracy": 7.8
  },
  "status": true,
  ...
}
```

#### Update Evaluation
```http
PUT /evaluations/:id
```

#### Delete Evaluation
```http
DELETE /evaluations/:id
```

---

## Status Codes

- `200` - Success
- `201` - Created
- `400` - Bad Request
- `401` - Unauthorized
- `403` - Forbidden
- `404` - Not Found
- `409` - Conflict
- `422` - Unprocessable Entity
- `500` - Internal Server Error

## Response Codes

- `RC000` - Success
- `RC001` - Created
- `RC002` - Updated
- `RC003` - Deleted
- `RC400` - Bad Request
- `RC404` - Not Found
- `RC500` - Internal Server Error

See `docs/RESPONSE_FORMAT.md` for complete list.

## Import Postman Collection

Import `postman_collection.json` into Postman to test all endpoints.
