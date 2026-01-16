# Repository Pattern Documentation

## Overview

Repository pattern implementation untuk semua model dalam sistem Prompt Generation API.

## Structure

```
internal/repository/
├── base_repository.go              # Base repository dengan CRUD operations
├── factory.go                      # Factory untuk inisialisasi semua repositories
├── prompt_repository.go            # Repository untuk Prompt
├── prompt_version_repository.go    # Repository untuk PromptVersion
├── prompt_block_repository.go      # Repository untuk PromptBlock
├── prompt_tag_repository.go        # Repository untuk PromptTag
├── prompt_constraint_repository.go # Repository untuk PromptConstraint
├── general_setting_repository.go   # Repository untuk GeneralSetting
├── prompt_output_repository.go     # Repository untuk PromptOutput
└── prompt_evaluation_repository.go # Repository untuk PromptEvaluation
```

## Usage

### Initialize Repositories

```go
import (
    "prompt-generation-api/internal/database"
    "prompt-generation-api/internal/repository"
)

// Get database instance
db := database.GetDB()

// Create all repositories
repos := repository.NewRepositories(db)
```

### Using Individual Repository

```go
// Create a prompt
prompt := &models.Prompt{
    Name:        "My Prompt",
    Type:        "IMAGE",
    Status:      "ACTIVE",
    Description: "A test prompt",
}
err := repos.Prompt.Create(prompt)

// Find by ID
var prompt models.Prompt
err := repos.Prompt.FindByID(1, &prompt)

// Find all
var prompts []models.Prompt
err := repos.Prompt.FindAll(&prompts)

// Update
prompt.Status = "INACTIVE"
err := repos.Prompt.Update(&prompt)

// Delete (soft delete)
err := repos.Prompt.Delete(1, &models.Prompt{})
```

## Base Repository Methods

All repositories inherit these methods:

- `Create(entity interface{}) error`
- `FindByID(id uint, entity interface{}) error`
- `FindAll(entities interface{}) error`
- `Update(entity interface{}) error`
- `Delete(id uint, entity interface{}) error`
- `Count(entity interface{}) (int64, error)`
- `FindWithPagination(entities interface{}, params PaginationParams) (*PaginationResult, error)`
- `FindWhere(entities interface{}, conditions map[string]interface{}) error`
- `FindOneWhere(entity interface{}, conditions map[string]interface{}) error`
- `Exists(entity interface{}, conditions map[string]interface{}) (bool, error)`

## Custom Repository Methods

### PromptRepository

```go
// Find by name
prompt, err := repos.Prompt.FindByName("My Prompt")

// Find by type
prompts, err := repos.Prompt.FindByType("IMAGE")

// Find by status
prompts, err := repos.Prompt.FindByStatus("ACTIVE")

// Find active prompts
prompts, err := repos.Prompt.FindActivePrompts()
```

### PromptVersionRepository

```go
// Find all versions of a prompt
versions, err := repos.PromptVersion.FindByPromptID(1)

// Find active version
version, err := repos.PromptVersion.FindActiveByPromptID(1)

// Find by model
versions, err := repos.PromptVersion.FindByModel("SDXL")

// Set active version
err := repos.PromptVersion.SetActiveVersion(promptID, versionID)
```

### PromptBlockRepository

```go
// Find blocks by version
blocks, err := repos.PromptBlock.FindByVersionID(1)

// Find by type
blocks, err := repos.PromptBlock.FindByType("IMAGE")

// Reorder blocks
blockIDs := []uint{3, 1, 2}
err := repos.PromptBlock.ReorderBlocks(versionID, blockIDs)
```

### PromptTagRepository

```go
// Find tags by prompt
tags, err := repos.PromptTag.FindByPromptID(1)

// Find by tag name
tags, err := repos.PromptTag.FindByTag("nature")

// Delete all tags for a prompt
err := repos.PromptTag.DeleteByPromptID(1)

// Bulk create tags
tags := []models.PromptTag{...}
err := repos.PromptTag.BulkCreate(tags)
```

### PromptConstraintRepository

```go
// Find constraints by version
constraints, err := repos.PromptConstraint.FindByVersionID(1)

// Find by type
constraints, err := repos.PromptConstraint.FindByType("EXCLUDE")

// Delete all constraints for a version
err := repos.PromptConstraint.DeleteByVersionID(1)
```

### GeneralSettingRepository

```go
// Find setting by version
setting, err := repos.GeneralSetting.FindByVersionID(1)

// Update setting
err := repos.GeneralSetting.UpdateByVersionID(versionID, setting)
```

### PromptOutputRepository

```go
// Find outputs by version
outputs, err := repos.PromptOutput.FindByVersionID(1)

// Find by type
outputs, err := repos.PromptOutput.FindByType("IMAGE")

// Count outputs
count, err := repos.PromptOutput.CountByVersionID(1)
```

### PromptEvaluationRepository

```go
// Find evaluations by output
evaluations, err := repos.PromptEvaluation.FindByOutputID(1)

// Find commercial ready
evaluations, err := repos.PromptEvaluation.FindCommercialReady()

// Get average scores
scores, err := repos.PromptEvaluation.GetAverageScoresByOutputID(1)
// scores = map[string]float64{
//     "style_consistency": 8.5,
//     "detail_quality": 9.0,
//     "emotion_accuracy": 7.8,
// }
```

## Pagination Example

```go
params := repository.PaginationParams{
    Page:    1,
    PerPage: 10,
    OrderBy: "created_at",
    Sort:    "desc",
}

var prompts []models.Prompt
result, err := repos.Prompt.(*repository.Repository).FindWithPagination(&prompts, params)

// result contains:
// - TotalItems: total number of records
// - TotalPages: total number of pages
// - CurrentPage: current page number
// - PerPage: items per page
```

## Advanced Queries

```go
// Find where
conditions := map[string]interface{}{
    "status": "ACTIVE",
    "type":   "IMAGE",
}
var prompts []models.Prompt
err := repos.Prompt.(*repository.Repository).FindWhere(&prompts, conditions)

// Find one where
var prompt models.Prompt
err := repos.Prompt.(*repository.Repository).FindOneWhere(&prompt, conditions)

// Check if exists
exists, err := repos.Prompt.(*repository.Repository).Exists(&models.Prompt{}, conditions)
```

## Best Practices

1. **Always use repositories** instead of direct DB access
2. **Use transactions** for operations that modify multiple tables
3. **Handle errors** properly at the service layer
4. **Use custom methods** for complex queries
5. **Keep business logic** in the service layer, not in repositories
