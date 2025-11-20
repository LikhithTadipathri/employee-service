# Testing Employee API in Postman

## Step 1: Download and Install Postman

- Go to https://www.postman.com/downloads/
- Download and install Postman for Windows

## Step 2: Import the Collection

1. Open Postman
2. Click on **Import** button (top left)
3. Select **File** tab
4. Choose the file: `Employee-API-Postman.json` from your project root
5. Click **Import**

The collection will now appear in your left sidebar with all pre-configured requests!

---

## Testing Guide

### 1️⃣ Health Check

**Request:** `GET /health`

- Tests if the server is running
- Expected Response: `{"status":"healthy"}`

### 2️⃣ Create Employee

**Request:** `POST /api/v1/employees`

**Steps:**

1. Click "Create Employee" request
2. Check the Body tab (it already has sample data)
3. Click **Send**
4. You'll get the employee with auto-generated ID

**Expected Response (201 Created):**

```json
{
  "success": true,
  "message": "Employee created successfully",
  "data": {
    "id": 1,
    "first_name": "John",
    "last_name": "Doe",
    "email": "john.doe@example.com",
    "phone": "+1-555-0123",
    "position": "Software Engineer",
    "salary": 75000,
    "hired_date": "2025-11-13T16:48:11Z",
    "created_at": "2025-11-13T16:48:11Z",
    "updated_at": "2025-11-13T16:48:11Z"
  }
}
```

**To Create More Employees:**

- Use "Create Employee - Jane" and "Create Employee - Mike" requests
- Or modify the JSON body with different data and send again

### 3️⃣ Get All Employees (with pagination)

**Request:** `GET /api/v1/employees?limit=10&offset=0`

**Steps:**

1. Click "Get All Employees" request
2. Click **Send**
3. You'll see all employees with pagination info

**Query Parameters:**

- `limit` - Number of records (default: 10, max: 100)
- `offset` - Skip N records (default: 0)

**Example:** `GET /api/v1/employees?limit=5&offset=0` - Get first 5 employees

### 4️⃣ Get Specific Employee

**Request:** `GET /api/v1/employees/{id}`

**Steps:**

1. Click "Get Employee by ID - 1" request
2. Change the ID in the URL if needed
3. Click **Send**

**To Get Different Employees:**

- Change the `{id}` in the URL path
- Example: `/api/v1/employees/2` for employee with ID 2

### 5️⃣ Update Employee

**Request:** `PUT /api/v1/employees/{id}`

**Steps:**

1. Click "Update Employee - ID 1" request
2. Modify the JSON body with fields you want to update
3. Click **Send**

**Note:** You can update ANY fields (all are optional):

```json
{
  "position": "Senior Software Engineer",
  "salary": 95000
}
```

Or update everything:

```json
{
  "first_name": "Janet",
  "last_name": "Williams",
  "email": "janet.williams@example.com",
  "phone": "+1-555-0999",
  "position": "Senior Product Manager",
  "salary": 105000
}
```

### 6️⃣ Delete Employee

**Request:** `DELETE /api/v1/employees/{id}`

**Steps:**

1. Click "Delete Employee - ID 3" request
2. Change the ID in URL if needed
3. Click **Send**
4. You'll get a success message

---

## Testing Workflow Example

Here's how to test all operations step by step:

1. **Health Check** - Verify server is running
2. **Create Employee - John** - Note down the ID (should be 1)
3. **Create Employee - Jane** - Note down the ID (should be 2)
4. **Create Employee - Mike** - Note down the ID (should be 3)
5. **Get All Employees** - See all 3 employees
6. **Get Employee by ID - 1** - View John's details
7. **Update Employee - ID 1** - Change John's position and salary
8. **Get Employee by ID - 1** - Verify the update
9. **Delete Employee - ID 3** - Delete Mike
10. **Get All Employees** - See only 2 employees left

---

## Advanced Testing

### Test Validation Errors

Click "Create Employee - Test Validation" request to test error handling.
It sends incomplete data, and you'll see validation errors:

```json
{
  "success": false,
  "message": "Validation failed",
  "errors": {
    "last_name": "Last name is required",
    "email": "Email is required",
    "phone": "Phone is required",
    "position": "Position is required"
  }
}
```

### Test Pagination

Modify the Get All Employees URL:

- `?limit=2&offset=0` - Get first 2 employees
- `?limit=2&offset=2` - Get employees 3-4
- `?limit=100&offset=0` - Get all (max 100 per page)

### Test Not Found

Try to GET/UPDATE/DELETE a non-existent employee:

- `GET /api/v1/employees/999` - Get error 404

```json
{
  "success": false,
  "message": "Employee not found"
}
```

---

## Tips for Using Postman

### Save Responses

- Response automatically saves in Postman
- Click tabs to see: Pretty, Raw, Preview

### Use Variables (Optional)

You can create environment variables for base URL:

1. Click gear icon → Environments
2. Create new environment
3. Add variable: `base_url` = `http://localhost:8080`
4. Use in requests: `{{base_url}}/api/v1/employees`

### Modify Request Body

- Click on a request
- Go to **Body** tab
- Modify the JSON and click **Send**
- Changes are NOT saved to collection by default (good for testing!)

### Check Response Times

- Response time shown in the bottom right
- Helps identify performance issues

---

## Troubleshooting

**Error: "Could not get any response"**

- Make sure the Go service is running: `go run .\cmd\employee-service\main.go`
- Check if port 8080 is in use

**Error: "Invalid JSON"**

- Make sure JSON is properly formatted
- Check for missing commas or quotes

**Error: "Validation failed"**

- Review the error messages in response
- Fill in all required fields (first_name, last_name, email, phone, position, salary)

**Error: "Employee not found"**

- The employee ID doesn't exist
- Use "Get All Employees" to see valid IDs

---

That's it! You're ready to test the API! 🚀
