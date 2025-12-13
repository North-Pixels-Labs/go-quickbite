# Postman Collection - New Endpoints

## New Endpoints Added to QuickBite API

Please add these requests to your Postman collection manually or import the updated collection.

---

## 7. Email OTP Login - Send OTP

**Method:** POST  
**URL:** `{{base_url}}/auth/login/email/send-otp`  
**Description:** Send OTP to email for passwordless login

**Body (JSON):**

```json
{
  "email": "{{test_email}}"
}
```

**Test Script:**

```javascript
pm.test("Status code is 200", function () {
  pm.response.to.have.status(200);
});
pm.test("OTP sent successfully", function () {
  var jsonData = pm.response.json();
  pm.expect(jsonData.success).to.eql(true);
});
```

---

## 8. Email OTP Login - Verify & Login

**Method:** POST  
**URL:** `{{base_url}}/auth/login/email/verify-otp`  
**Description:** Login using email and OTP code

**Body (JSON):**

```json
{
  "email": "{{test_email}}",
  "otp": "{{email_otp}}"
}
```

**Test Script:**

```javascript
pm.test("Status code is 200", function () {
  pm.response.to.have.status(200);
});
pm.test("Login successful", function () {
  var jsonData = pm.response.json();
  pm.expect(jsonData.success).to.eql(true);
  pm.expect(jsonData.data).to.have.property("access_token");
  pm.collectionVariables.set("access_token", jsonData.data.access_token);
  pm.collectionVariables.set("refresh_token", jsonData.data.refresh_token);
});
```

---

## 9. Phone OTP Login - Send OTP

**Method:** POST  
**URL:** `{{base_url}}/auth/login/phone/send-otp`  
**Description:** Send OTP to phone via SMS for passwordless login

**Body (JSON):**

```json
{
  "phone": "{{test_phone}}"
}
```

**Test Script:**

```javascript
pm.test("Status code is 200", function () {
  pm.response.to.have.status(200);
});
pm.test("OTP sent successfully", function () {
  var jsonData = pm.response.json();
  pm.expect(jsonData.success).to.eql(true);
});
```

---

## 10. Phone OTP Login - Verify & Login

**Method:** POST  
**URL:** `{{base_url}}/auth/login/phone/verify-otp`  
**Description:** Login using phone and OTP code

**Body (JSON):**

```json
{
  "phone": "{{test_phone}}",
  "otp": "{{phone_otp}}"
}
```

**Test Script:**

```javascript
pm.test("Status code is 200", function () {
  pm.response.to.have.status(200);
});
pm.test("Login successful", function () {
  var jsonData = pm.response.json();
  pm.expect(jsonData.success).to.eql(true);
  pm.expect(jsonData.data).to.have.property("access_token");
  pm.collectionVariables.set("access_token", jsonData.data.access_token);
  pm.collectionVariables.set("refresh_token", jsonData.data.refresh_token);
});
```

---

## 11. Refresh Token

**Method:** POST  
**URL:** `{{base_url}}/auth/refresh`  
**Description:** Get new access token using refresh token

**Body (JSON):**

```json
{
  "refresh_token": "{{refresh_token}}"
}
```

**Test Script:**

```javascript
pm.test("Status code is 200", function () {
  pm.response.to.have.status(200);
});
pm.test("Token refreshed", function () {
  var jsonData = pm.response.json();
  pm.expect(jsonData.success).to.eql(true);
  pm.collectionVariables.set("access_token", jsonData.data.access_token);
  pm.collectionVariables.set("refresh_token", jsonData.data.refresh_token);
});
```

---

## 12. Logout (Regular)

**Method:** POST  
**URL:** `{{base_url}}/auth/logout`  
**Description:** Logout user (revokes refresh tokens)

**Headers:**

```
Authorization: Bearer {{access_token}}
```

**Test Script:**

```javascript
pm.test("Status code is 200", function () {
  pm.response.to.have.status(200);
});
pm.test("Logout successful", function () {
  var jsonData = pm.response.json();
  pm.expect(jsonData.success).to.eql(true);
  // Clear tokens
  pm.collectionVariables.set("access_token", "");
  pm.collectionVariables.set("refresh_token", "");
});
```

---

## 13. Logout with Blacklist

**Method:** POST  
**URL:** `{{base_url}}/auth/logout/blacklist`  
**Description:** Logout user and blacklist access token (immediate revocation)

**Headers:**

```
Authorization: Bearer {{access_token}}
```

**Test Script:**

```javascript
pm.test("Status code is 200", function () {
  pm.response.to.have.status(200);
});
pm.test("Logout successful", function () {
  var jsonData = pm.response.json();
  pm.expect(jsonData.success).to.eql(true);
  // Clear tokens
  pm.collectionVariables.set("access_token", "");
  pm.collectionVariables.set("refresh_token", "");
});
```

---

## Collection Variables to Add

Add these new variables to your collection:

| Variable        | Initial Value | Description                       |
| --------------- | ------------- | --------------------------------- |
| `access_token`  | (empty)       | Short-lived access token (15 min) |
| `refresh_token` | (empty)       | Long-lived refresh token (7 days) |

**Note:** The old `token` variable can be removed or kept for backward compatibility.

---

## Updated Test Scripts for Existing Endpoints

### Update "5. Register Customer" Test Script:

```javascript
pm.test("Status code is 201", function () {
  pm.response.to.have.status(201);
});
pm.test("Registration successful", function () {
  var jsonData = pm.response.json();
  pm.expect(jsonData.success).to.eql(true);
  pm.expect(jsonData.data).to.have.property("access_token");
  pm.collectionVariables.set("access_token", jsonData.data.access_token);
  pm.collectionVariables.set("refresh_token", jsonData.data.refresh_token);
});
```

### Update "6. Login" Test Script:

```javascript
pm.test("Status code is 200", function () {
  pm.response.to.have.status(200);
});
pm.test("Login successful", function () {
  var jsonData = pm.response.json();
  pm.expect(jsonData.success).to.eql(true);
  pm.expect(jsonData.data).to.have.property("access_token");
  pm.collectionVariables.set("access_token", jsonData.data.access_token);
  pm.collectionVariables.set("refresh_token", jsonData.data.refresh_token);
});
```

---

## Testing Flow

### Complete OTP Login Flow (Email):

1. Run "7. Email OTP Login - Send OTP"
2. Check console/email for OTP
3. Update `email_otp` variable
4. Run "8. Email OTP Login - Verify & Login"
5. Tokens automatically saved

### Complete OTP Login Flow (Phone):

1. Run "9. Phone OTP Login - Send OTP"
2. Check SMS for OTP
3. Update `phone_otp` variable
4. Run "10. Phone OTP Login - Verify & Login"
5. Tokens automatically saved

### Token Refresh Flow:

1. Wait for access token to expire (15 min) OR
2. Run "11. Refresh Token" anytime
3. New tokens automatically saved

### Logout Flow:

1. Run "12. Logout (Regular)" for normal logout OR
2. Run "13. Logout with Blacklist" for immediate revocation
3. Tokens automatically cleared

---

## Quick Import (JSON)

You can also import this JSON snippet into your collection:

```json
{
  "name": "OTP Login & Logout",
  "item": [
    {
      "name": "Email OTP Login - Send",
      "request": {
        "method": "POST",
        "header": [{ "key": "Content-Type", "value": "application/json" }],
        "body": {
          "mode": "raw",
          "raw": "{\"email\": \"{{test_email}}\"}"
        },
        "url": {
          "raw": "{{base_url}}/auth/login/email/send-otp",
          "host": ["{{base_url}}"],
          "path": ["auth", "login", "email", "send-otp"]
        }
      }
    },
    {
      "name": "Email OTP Login - Verify",
      "request": {
        "method": "POST",
        "header": [{ "key": "Content-Type", "value": "application/json" }],
        "body": {
          "mode": "raw",
          "raw": "{\"email\": \"{{test_email}}\", \"otp\": \"{{email_otp}}\"}"
        },
        "url": {
          "raw": "{{base_url}}/auth/login/email/verify-otp",
          "host": ["{{base_url}}"],
          "path": ["auth", "login", "email", "verify-otp"]
        }
      }
    },
    {
      "name": "Phone OTP Login - Send",
      "request": {
        "method": "POST",
        "header": [{ "key": "Content-Type", "value": "application/json" }],
        "body": {
          "mode": "raw",
          "raw": "{\"phone\": \"{{test_phone}}\"}"
        },
        "url": {
          "raw": "{{base_url}}/auth/login/phone/send-otp",
          "host": ["{{base_url}}"],
          "path": ["auth", "login", "phone", "send-otp"]
        }
      }
    },
    {
      "name": "Phone OTP Login - Verify",
      "request": {
        "method": "POST",
        "header": [{ "key": "Content-Type", "value": "application/json" }],
        "body": {
          "mode": "raw",
          "raw": "{\"phone\": \"{{test_phone}}\", \"otp\": \"{{phone_otp}}\"}"
        },
        "url": {
          "raw": "{{base_url}}/auth/login/phone/verify-otp",
          "host": ["{{base_url}}"],
          "path": ["auth", "login", "phone", "verify-otp"]
        }
      }
    },
    {
      "name": "Refresh Token",
      "request": {
        "method": "POST",
        "header": [{ "key": "Content-Type", "value": "application/json" }],
        "body": {
          "mode": "raw",
          "raw": "{\"refresh_token\": \"{{refresh_token}}\"}"
        },
        "url": {
          "raw": "{{base_url}}/auth/refresh",
          "host": ["{{base_url}}"],
          "path": ["auth", "refresh"]
        }
      }
    },
    {
      "name": "Logout",
      "request": {
        "method": "POST",
        "header": [
          { "key": "Authorization", "value": "Bearer {{access_token}}" }
        ],
        "url": {
          "raw": "{{base_url}}/auth/logout",
          "host": ["{{base_url}}"],
          "path": ["auth", "logout"]
        }
      }
    },
    {
      "name": "Logout with Blacklist",
      "request": {
        "method": "POST",
        "header": [
          { "key": "Authorization", "value": "Bearer {{access_token}}" }
        ],
        "url": {
          "raw": "{{base_url}}/auth/logout/blacklist",
          "host": ["{{base_url}}"],
          "path": ["auth", "logout", "blacklist"]
        }
      }
    }
  ]
}
```

---

## Summary

**New Endpoints:** 7 endpoints added

- 2 for Email OTP Login
- 2 for Phone OTP Login
- 1 for Token Refresh
- 2 for Logout (regular + blacklist)

**New Variables:** 2 variables added

- `access_token` - Short-lived token
- `refresh_token` - Long-lived token

**Security:** All tokens now hashed in database (SHA-256)
