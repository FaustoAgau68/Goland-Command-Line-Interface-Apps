# ERD Title: Clothing E-Commerce System

---

## 1. Entities & Attributes:

### A. Entity: `users`
- `id` (PK, AI) `INT`
- `email` `VARCHAR(255)` — must be unique
- `password` `VARCHAR(255)`

### B. Entity: `user_profiles`
- `id` (PK, AI) `INT`
- `userId` `INT` — unique, FK → `users.id`
- `name` `VARCHAR(255)`

### C. Entity: `cloths`
- `id` (PK, AI) `INT`
- `name` `VARCHAR(255)`
- `price` `INT`
- `size` `VARCHAR(50)`
- `color` `VARCHAR(50)`
- `stock` `INT`
- `description` `TEXT` (nullable)

### D. Entity: `transactions`
- `id` (PK, AI) `INT`
- `userId` `INT` — FK → `users.id`
- `total` `INT`

### E. Entity: `transaction_details`
- `id` (PK, AI) `INT`
- `transactionId` `INT` — FK → `transactions.id`
- `clothId` `INT` — FK → `cloths.id`
- `price` `INT`
- `qty` `INT`
- `total` `INT`

### F. Entity: `user_cloth_favorites`
- `userId` `INT` — FK → `users.id`
- `clothId` `INT` — FK → `cloths.id`
- **Composite Primary Key:** (`userId`, `clothId`)

---

## 2. Relationships:

### 1. `users` ↔ `user_profiles`
- **Type:** One to One
- **Description:** Each user has exactly one profile. The `user_profiles.userId` is unique and references `users.id`.

### 2. `users` ↔ `transactions`
- **Type:** One to Many
- **Description:** One user can make many transactions. Each transaction belongs to one user.

### 3. `transactions` ↔ `transaction_details`
- **Type:** One to Many
- **Description:** Each transaction can contain multiple items. Each detail refers to one transaction.

### 4. `cloths` ↔ `transaction_details`
- **Type:** One to Many
- **Description:** Each cloth can appear in many transaction details. Each detail refers to one cloth.

### 5. `users` ↔ `cloths` (via `user_cloth_favorites`)
- **Type:** Many to Many
- **Description:** A user can favorite many clothes, and each cloth can be favorited by many users.

| userId | clothId |
|--------|---------|
|   1    |    2    |
|   1    |    5    |
|   2    |    3    |
|   2    |    2    |
|   3    |    1    |

---

## 3. Integrity Constraints:
- All primary keys are unique and auto-incremented (except for `user_cloth_favorites`).
- `users.email` must be unique and not null.
- `user_profiles.userId` must be unique and reference an existing user.
- `transaction_details.qty` and `price` must be positive integers.
- `user_cloth_favorites` enforces a unique combination of (`userId`, `clothId`) to avoid duplicate favorites.

---

## 4. Additional Notes:
- The system supports core e-commerce functionality including user registration, product listings, transactions, and the ability for users to favorite clothing items.
- All monetary fields are stored as `INT` to avoid floating-point precision issues (e.g., store in smallest currency unit).
- Separation of `users` and `user_profiles` allows scalable profile management without affecting authentication logic.

