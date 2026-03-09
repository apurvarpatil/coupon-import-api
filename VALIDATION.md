# Validation Rules Documentation

## Promotion Code Validation

This document describes all validation rules applied to promotional coupons during import.

### Required Fields

All fields listed below are **required** and must be present in the CSV:

| Field | Type | Description |
|-------|------|-------------|
| `code` | string | Unique identifier for the coupon |
| `discount_type` | string | Type of discount: `percentage` or `fixed_amount` |
| `discount_value` | number | The discount amount |
| `currency` | string | ISO 4217 currency code (e.g., EUR, USD, GBP) |
| `min_order_value` | number | Minimum order value to apply the coupon |
| `valid_from` | datetime | Start of the validity period |
| `valid_until` | datetime | End of the validity period |
| `max_uses` | integer | How many times this code can be redeemed (0 = unlimited) |
| `use_count` | integer | How many times this code has been redeemed so far |

---

## Validation Rules

### 1. Code Format Validation

**Rule:** Code must be uppercase alphanumeric with hyphens only.

**Valid Examples:**
- `EMMA-SPRNG-2025-AB12`
- `SUMMER2024`
- `WELCOME-10`
- `A1B2-C3D4`

**Invalid Examples:**
- `emma-sprng-2025` ❌ (lowercase)
- `SUMMER 2024` ❌ (contains space)
- `WELCOME@10` ❌ (special character)
- `discount_code` ❌ (underscore not allowed)

**Error Messages:**
- "code must contain only uppercase letters, numbers, and hyphens"
- "code must be uppercase"
- "code cannot contain spaces"

---

### 2. Code Uniqueness

**Rule:** Each code must be unique across the system and within the import file.

**Validation:**
- Check against existing codes in database
- Check for duplicates within the same CSV file

**Error Message:**
- "code 'XXXXX' is not unique, already exists"

---

### 3. Discount Type Validation

**Rule:** Must be exactly `percentage` or `fixed_amount` (case-insensitive in CSV, normalized internally).

**Valid Values:**
- `percentage`
- `fixed_amount`

**Invalid Examples:**
- `percent` ❌
- `fixed` ❌
- `discount` ❌
- Empty value ❌

**Error Message:**
- "discount_type must be either 'percentage' or 'fixed_amount'"

---

### 4. Discount Value Validation

**Rule:** Must be a positive number greater than 0.

**Additional Rules:**
- For `percentage` type: Cannot exceed 100
- For `fixed_amount` type: Should be less than min_order_value

**Valid Examples:**
- `percentage` with value `20.00` ✓
- `percentage` with value `99.99` ✓
- `fixed_amount` with value `15.00` ✓

**Invalid Examples:**
- `-10` ❌ (negative)
- `0` ❌ (zero)
- `150` for percentage ❌ (exceeds 100%)

**Error Messages:**
- "discount_value must be greater than 0"
- "discount_value cannot exceed 100 for percentage discounts"
- "discount_value should be less than min_order_value for fixed_amount discounts"

---

### 5. Currency Validation

**Rule:** Must be a valid ISO 4217 currency code (always required).

**Supported Currencies:**
- `USD` - US Dollar
- `EUR` - Euro
- `GBP` - British Pound
- `JPY` - Japanese Yen
- `AUD` - Australian Dollar
- `CAD` - Canadian Dollar
- `CHF` - Swiss Franc
- `CNY` - Chinese Yuan
- `SEK` - Swedish Krona
- `NZD` - New Zealand Dollar
- `INR` - Indian Rupee
- `BRL` - Brazilian Real

**Valid Examples:**
- `EUR` ✓
- `USD` ✓
- `GBP` ✓

**Invalid Examples:**
- Empty value ❌
- `EURO` ❌ (not ISO code)
- `$` ❌ (symbol not allowed)
- `usd` (converted to `USD` automatically)

**Error Messages:**
- "currency is required"
- "currency 'XXX' is not a valid ISO 4217 code"

---

### 6. Minimum Order Value Validation

**Rule:** Cannot be negative.

**Valid Examples:**
- `0` ✓ (no minimum)
- `50.00` ✓
- `100.50` ✓

**Invalid Examples:**
- `-10` ❌

**Error Message:**
- "min_order_value cannot be negative"

---

### 7. Date Validation

#### Valid Date Formats

The system accepts multiple date formats:
- `2006-01-02` (ISO 8601 date)
- `2006-01-02T15:04:05Z` (ISO 8601 datetime with timezone)
- `2006-01-02 15:04:05` (datetime)
- `01/02/2006` (US format)
- `02/01/2006` (EU format)

**Examples:**
- `2026-03-15` ✓
- `2026-03-15T10:30:00Z` ✓
- `2026-03-15 10:30:00` ✓

#### Date Range Rule

**Rule:** `valid_until` must be after `valid_from`.

**Valid Example:**
- `valid_from`: `2026-01-01`
- `valid_until`: `2026-12-31` ✓

**Invalid Example:**
- `valid_from`: `2026-12-31`
- `valid_until`: `2026-01-01` ❌

**Error Messages:**
- "valid_from is required"
- "valid_until is required"
- "valid_until must be after valid_from"
- "unable to parse date: XXXX"

#### Expiry Warning

**Warning:** If `valid_until` is in the past, a warning is added:
- "valid_until is in the past (2025-12-31)"

Note: This is treated as an error to prevent importing expired codes.

---

### 8. Max Uses Validation

**Rule:** Cannot be negative. 0 means unlimited uses.

**Valid Examples:**
- `0` ✓ (unlimited)
- `100` ✓
- `5000` ✓

**Invalid Examples:**
- `-1` ❌

**Error Message:**
- "max_uses cannot be negative"

---

### 9. Use Count Validation

**Rule:** 
- Cannot be negative
- Cannot exceed `max_uses` (if max_uses > 0)

**Valid Examples:**
- `use_count`: `50`, `max_uses`: `100` ✓
- `use_count`: `0`, `max_uses`: `0` ✓

**Invalid Examples:**
- `use_count`: `-5` ❌
- `use_count`: `150`, `max_uses`: `100` ❌

**Error Messages:**
- "use_count cannot be negative"
- "use_count cannot exceed max_uses"

---

## CSV Format Requirements

### Header Row

The CSV **must** include a header row with the following column names (case-insensitive):

```csv
code,discount_type,discount_value,currency,min_order_value,valid_from,valid_until,max_uses,use_count
```

### Example Valid CSV

```csv
code,discount_type,discount_value,currency,min_order_value,valid_from,valid_until,max_uses,use_count
EMMA-SPRNG-2025-AB12,percentage,20.00,EUR,50.00,2025-03-01,2025-06-30,1000,0
SUMMER-2026-SAVE25,percentage,25.00,USD,100.00,2026-06-01,2026-08-31,5000,0
WELCOME-10OFF,fixed_amount,10.00,EUR,30.00,2026-01-01,2026-12-31,10000,0
```

---

## Error Handling Strategy

### Partial Import Success

**Key Feature:** When a file contains errors, **valid records are still imported**.

**How it works:**
1. File is processed row by row
2. Each row is validated independently
3. Valid rows are saved to the database
4. Invalid rows are tracked with specific error messages
5. Import completes with summary of successes and failures

### Error Response Format

Failed records include:
- `rowNumber`: Line number in the CSV file
- `code`: The coupon code (if parseable)
- `errors`: Array of specific validation error messages
- `rawData`: The original CSV row data

**Example:**
```json
{
  "rowNumber": 5,
  "code": "INVALID-CODE",
  "errors": [
    "discount_type must be either 'percentage' or 'fixed_amount'",
    "discount_value cannot exceed 100 for percentage discounts"
  ],
  "rawData": "INVALID-CODE,invalid_type,150.00,USD,50.00,2026-01-01,2026-12-31,100,0"
}
```

### Re-uploading Failed Records

The marketing team can:
1. Download/view the failed records from the API response
2. Fix the errors in those specific rows
3. Create a new CSV with only the corrected records
4. Upload again as a new import

---

## Performance Considerations

### Large File Handling

The service is optimized for files up to **500,000 records**:

- **Streaming Processing:** Records are processed one at a time, not loaded entirely into memory
- **Batch Updates:** Progress is updated every 1,000 records
- **Buffered Reading:** Uses buffered I/O for efficient file reading
- **Async Processing:** Import runs in background goroutine
- **Limited Error Storage:** Only first 100 failed records are stored in memory

### Processing Speed

Approximate processing time:
- ~1ms per record validation
- For 500,000 records: ~8-10 minutes
- Progress is visible in real-time via status endpoint

---

## API Usage

### Check Import Status

```bash
# Basic status (no failure details)
curl http://localhost:8080/coupon-import-api/v1/imports/{id}

# Include detailed failure information
curl http://localhost:8080/coupon-import-api/v1/imports/{id}?include_failures=true
```

### Response Fields

| Field | Description |
|-------|-------------|
| `status` | PENDING, PROCESSING, COMPLETED, or FAILED |
| `totalRecords` | Total records in CSV (excluding header) |
| `successCount` | Number of successfully imported records |
| `failureCount` | Number of failed validations |
| `processedRecords` | Number of records processed so far |
| `progressPercentage` | Completion percentage (0-100) |
| `failedRecords` | Array of failed records (if include_failures=true) |

---

## Best Practices

### For Marketing Team

1. **Test with small files first** - Upload a sample with 10-20 records to verify format
2. **Use the error CSV** - Contains only the problematic records you mentioned
3. **Check expiry dates** - Ensure `valid_until` is in the future
4. **Verify currency codes** - Use standard ISO 4217 codes
5. **Avoid duplicates** - Check existing codes before uploading

### For Developers

1. **Monitor processing** - Check progress regularly for large imports
2. **Handle async nature** - Don't expect immediate completion
3. **Limit error storage** - Only first 100 failures stored to prevent memory issues
4. **Add database indexes** - Index on `code` field for uniqueness checks
5. **Consider pagination** - For listing imports with many failures

