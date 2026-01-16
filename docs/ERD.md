# Entity Relationship Diagram (ERD)

## Database Schema

```mermaid
erDiagram
    PROMPTS ||--o{ PROMPT_VERSIONS : "has many"
    PROMPTS ||--o{ PROMPT_TAGS : "has many"
    
    PROMPT_VERSIONS ||--o{ PROMPT_BLOCKS : "has many"
    PROMPT_VERSIONS ||--o{ PROMPT_CONSTRAINTS : "has many"
    PROMPT_VERSIONS ||--|| GENERAL_SETTINGS : "has one"
    PROMPT_VERSIONS ||--o{ PROMPT_OUTPUTS : "generates"
    
    PROMPT_OUTPUTS ||--o{ PROMPT_EVALUATIONS : "evaluated by"

    PROMPTS {
        uint id PK
        timestamp created_at
        timestamp updated_at
        timestamp deleted_at
        string name
        string type "IMAGE, VIDEO"
        string status "ACTIVE, DEPRECATED, DEACTIVE"
        string description
    }

    PROMPT_VERSIONS {
        uint id PK
        timestamp created_at
        timestamp updated_at
        timestamp deleted_at
        uint prompt_id FK
        string version "1.0.0"
        string model "SDXL, DALLE"
        bool is_active
        string notes
    }

    PROMPT_BLOCKS {
        uint id PK
        timestamp created_at
        timestamp updated_at
        timestamp deleted_at
        uint prompt_version_id FK
        string type "TEXT, STYLE, SUBJECT"
        string content
        int order
    }

    PROMPT_TAGS {
        uint id PK
        timestamp created_at
        timestamp updated_at
        timestamp deleted_at
        uint prompt_id FK
        string tag
    }

    PROMPT_CONSTRAINTS {
        uint id PK
        timestamp created_at
        timestamp updated_at
        timestamp deleted_at
        uint prompt_version_id FK
        string type "EXCLUDE, INCLUDE"
        string value
    }

    GENERAL_SETTINGS {
        uint id PK
        timestamp created_at
        timestamp updated_at
        timestamp deleted_at
        uint prompt_version_id FK
        string aspect_ratio "16:9, 1:1"
        int steps
        float guidance
        string seed
        string resolution "1024x1024"
    }

    PROMPT_OUTPUTS {
        uint id PK
        timestamp created_at
        timestamp updated_at
        timestamp deleted_at
        uint prompt_version_id FK
        string output_url
        string output_type "IMAGE, VIDEO"
    }

    PROMPT_EVALUATIONS {
        uint id PK
        timestamp created_at
        timestamp updated_at
        timestamp deleted_at
        uint prompt_output_id FK
        int style_consistency "1-10"
        int detail_quality "1-10"
        int emotion_accuracy "1-10"
        bool commercial_ready
        string notes
    }
```

## Relationship Details

### 1. PROMPTS → PROMPT_VERSIONS (One-to-Many)
- Satu prompt bisa memiliki banyak versi
- Setiap versi mewakili iterasi atau variasi prompt untuk model AI yang berbeda

### 2. PROMPTS → PROMPT_TAGS (One-to-Many)
- Satu prompt bisa memiliki banyak tag untuk kategorisasi
- Tag memudahkan pencarian dan filtering prompt

### 3. PROMPT_VERSIONS → PROMPT_BLOCKS (One-to-Many)
- Satu versi prompt terdiri dari banyak block
- Block adalah komponen penyusun prompt (subject, style, environment, dll)
- Block memiliki urutan (order) untuk menyusun prompt final

### 4. PROMPT_VERSIONS → PROMPT_CONSTRAINTS (One-to-Many)
- Satu versi prompt bisa memiliki banyak constraint
- Constraint mendefinisikan apa yang harus dihindari atau dimasukkan dalam generasi

### 5. PROMPT_VERSIONS → GENERAL_SETTINGS (One-to-One)
- Setiap versi prompt memiliki satu set pengaturan generasi
- Pengaturan mencakup aspect ratio, steps, guidance, seed, resolution

### 6. PROMPT_VERSIONS → PROMPT_OUTPUTS (One-to-Many)
- Satu versi prompt bisa menghasilkan banyak output
- Output adalah hasil generasi dari AI model

### 7. PROMPT_OUTPUTS → PROMPT_EVALUATIONS (One-to-Many)
- Setiap output bisa dievaluasi berkali-kali
- Evaluasi mengukur kualitas hasil generasi (konsistensi style, detail, emosi)

## Database Features

### Soft Deletes
Semua tabel menggunakan soft delete (`deleted_at`) yang memungkinkan:
- Data "dihapus" tanpa benar-benar dihilangkan dari database
- Recovery data yang tidak sengaja terhapus
- Audit trail untuk compliance

### Timestamps
Semua tabel memiliki:
- `created_at`: Waktu record dibuat
- `updated_at`: Waktu record terakhir diupdate
- `deleted_at`: Waktu record di-soft delete (nullable)

### Primary Keys
- Semua tabel menggunakan `uint` sebagai primary key auto-increment
- Menggunakan GORM convention dengan field `ID`

### Foreign Keys
- Relasi antar tabel menggunakan foreign key constraints
- Naming convention: `{table_name}_id` (misal: `prompt_id`, `prompt_version_id`)

## Example Data Flow

```
1. Create PROMPT
   ↓
2. Create PROMPT_VERSION (linked to prompt)
   ↓
3. Create PROMPT_BLOCKS (multiple, linked to version)
   ↓
4. Create GENERAL_SETTINGS (linked to version)
   ↓
5. Create PROMPT_CONSTRAINTS (optional, linked to version)
   ↓
6. Generate AI Output → Create PROMPT_OUTPUT
   ↓
7. Evaluate Output → Create PROMPT_EVALUATION
```
