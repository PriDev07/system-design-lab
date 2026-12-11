
# Multi-User Blogging Platform

> System Design Masterclass — Arpit Bhayani
> Topic: Designing a Multi-User Blogging Platform (Similar to Medium)
> Focus: Database Design & Key Design Decisions
> Implementation: To be added in upcoming sessions

## 1. Problem Statement

Design a blogging platform similar to [Medium](https://medium.com/), where multiple users can create, manage, and publish blogs.

### Basic Requirements

1. Multiple users can register on the platform.
2. Each user can create multiple blogs.
3. Each blog belongs to one author.
4. Users can publish and delete their blogs.
5. Users have a profile containing their name and bio.

### Relationship

One user can have multiple blogs, but each blog belongs to one user.

**Relationship: One-to-Many (1:N)**

---

## 2. Database Design

We start with two primary tables:

### A. Users Table

Stores user profile information.

| Column | Description            |
| ------ | ---------------------- |
| id     | Unique user identifier |
| name   | User's name            |
| bio    | Short user biography   |

### B. Blogs Table

Stores blog information.

| Column       | Description                           |
| ------------ | ------------------------------------- |
| id           | Unique blog identifier                |
| is_deleted   | Indicates whether the blog is deleted |
| author_id    | Reference to the author/user          |
| published_at | Blog publication date and time        |
| title        | Blog title                            |
| body         | Blog content                          |

### Database Relationship Diagram

```mermaid
erDiagram
    USERS ||--o{ BLOGS : writes

    USERS {
        BIGINT id PK
        VARCHAR name
        VARCHAR bio
    }

    BLOGS {
        BIGINT id PK
        BOOLEAN is_deleted
        BIGINT author_id FK
        TIMESTAMP published_at
        VARCHAR title
        TEXT body
    }
```

### Important Design Decision

The `author_id` column in the Blogs table acts as a foreign key referencing `users.id`.

This establishes the one-to-many relationship without requiring an additional mapping table.

---

## 3. Design Decision 1: Soft Delete vs Hard Delete

### Problem

What should happen when a user deletes a blog?

There are two approaches:

**Approach A: Hard Delete**

Permanently remove the blog record from the database.

```sql
DELETE FROM blogs
WHERE id = 101;
```

Disadvantages:

- Recovery becomes difficult.
- Historical information is lost.
- Audit and archival requirements become harder to satisfy.

**Approach B: Soft Delete**

Instead of physically deleting the record, update its deletion status.

```sql
UPDATE blogs
SET is_deleted = TRUE
WHERE id = 101;
```

The blog remains in the database but is treated as deleted by the application.

### Why Soft Delete?

1. **Recoverability:** Deleted blogs can be restored.
2. **Archival:** Historical records remain available.
3. **Auditability:** The original record is retained.
4. **Application simplicity:** Restoration can be implemented through another update.

### Retrieving Active Blogs

```sql
SELECT *
FROM blogs
WHERE is_deleted = FALSE;
```

### Restoring a Deleted Blog

```sql
UPDATE blogs
SET is_deleted = FALSE
WHERE id = 101;
```

### Important Database Consideration

Soft deletion avoids physically removing the row immediately, but it is not completely free.

- Updates still generate database writes.
- Indexes may need maintenance.
- Old row versions may require cleanup depending on the database engine.
- Additional filtering is needed when retrieving active records.

Hard deletes also have storage and index maintenance costs. Soft deletion is primarily a business and data-lifecycle decision, not a universal database performance optimization.

---

## 4. Design Decision 2: Column Types — Short Text vs Long Text

Consider two columns:

- `bio`: User biography.
- `body`: Complete blog content.

Should both use the same data type?

Not necessarily.

### A. Short Text — Bio

A user's bio is generally short.

Examples:

- Software Engineer
- Technology enthusiast
- Backend developer interested in distributed systems.

We can use a bounded string type such as `VARCHAR`.

```sql
bio VARCHAR(500)
```

The exact limit depends on product requirements.

Short text can generally be stored efficiently alongside other row data.

### B. Long Text — Blog Body

A blog can contain thousands of words or more.

Example:

```text
Title: Understanding Distributed Systems

Body:
Distributed systems are collections of independent
computers that communicate with each other...

[Thousands of additional words]
```

We can use a long-text type such as `TEXT`.

```sql
body TEXT
```

### Why Separate Long Text?

The database may store large values separately from the main row.

This can help avoid carrying large content unnecessarily when retrieving only metadata.

For example:

```sql
-- Fetch only blog metadata
SELECT id, title, author_id, published_at
FROM blogs
WHERE is_deleted = FALSE;
```

When the actual content is required:

```sql
SELECT body
FROM blogs
WHERE id = 101;
```

### Important Database Internals

The exact storage mechanism depends on the database engine.

For example:

- PostgreSQL uses TOAST to handle large field values, including compression and out-of-line storage when appropriate.
- MySQL InnoDB can store large variable-length columns off-page depending on row format and value size.

**Key takeaway:** Short text and long text have different access patterns. Choose column types and retrieval patterns accordingly.

---

## 5. Design Decision 3: How Should We Store Date and Time?

Consider the `published_at` column.

We need to store when a blog was published.

There are three approaches discussed in the session.

### Approach A: Native Datetime Type

Store the date and time using the database's native date/time type.

Example:

```text
2026-12-11 18:30:00
```

SQL:

```sql
published_at TIMESTAMP
```

Advantages:

- Readable.
- Database supports date/time operations.
- Easy filtering and sorting.
- Easier date arithmetic.

### Approach B: Epoch Timestamp

Store time as an integer representing the number of seconds or milliseconds since Unix Epoch.

Unix Epoch:

```text
1970-01-01 00:00:00 UTC
```

Example:

```text
1797013800
```

SQL:

```sql
published_at BIGINT
```

Advantages:

- Compact representation.
- Easy to compare numerically.
- Convenient for transferring timestamps between systems.

Disadvantages:

- Not human-readable.
- Requires conversion for date-based queries.
- Seconds vs milliseconds must be consistently defined.

### Approach C: Custom Date Format (YYYYMMDD)

Store the date in a custom numeric or string format.

Example:

```text
20261211
```

SQL:

```sql
published_date INT
```

Advantages:

- Compact date-only representation.
- Easy to compare chronologically when consistently formatted.
- Useful for date-based grouping and reporting.

Disadvantages:

- Does not represent time of day.
- Requires conversion for date arithmetic.
- Invalid dates can be represented unless validated.

### Comparison

| Approach        | Example             | Best suited for                  |
| --------------- | ------------------- | -------------------------------- |
| Native datetime | 2026-12-11 18:30:00 | General application timestamps   |
| Epoch integer   | 1797013800          | Numeric timestamp representation |
| YYYYMMDD        | 20261211            | Date-only storage                |

### My Learning Notes

For most blogging applications, native datetime/timestamp storage is a good default.

Additional considerations:

- Store timestamps consistently in UTC.
- Consider timezone-aware database types.
- Convert to the user's local timezone at the application layer.
- Use a separate date-only field if the business requirement is genuinely date-based.

For PostgreSQL, `TIMESTAMPTZ` is a useful choice for publication timestamps.

---

## 6. Current Database Schema (Conceptual)

```sql
CREATE TABLE users (
    id BIGINT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    bio VARCHAR(500)
);

CREATE TABLE blogs (
    id BIGINT PRIMARY KEY,
    is_deleted BOOLEAN DEFAULT FALSE,
    author_id BIGINT NOT NULL,
    published_at TIMESTAMPTZ,
    title VARCHAR(255) NOT NULL,
    body TEXT,

    FOREIGN KEY (author_id) REFERENCES users(id)
);
```

This is the initial conceptual schema. Indexes, constraints, publication states, and other fields can be introduced as the design evolves.

---

## 7. Key Learnings So Far

1. One user can own multiple blogs: One-to-Many relationship.
2. Foreign keys establish relationships between tables.
3. Soft deletion provides recoverability and preserves historical records.
4. Short and long text have different storage and access patterns.
5. Database engines can optimize large text storage internally.
6. Native datetime, epoch integers, and custom date formats have different trade-offs.
7. UTC is a useful standard for storing application timestamps.

---

## 8. Questions for Revision

1. Why do we need a foreign key in the blogs table?
2. Why is this a One-to-Many relationship rather than Many-to-Many?
3. What is the difference between soft delete and hard delete?
4. Does soft deletion always improve database performance?
5. Why might we use `VARCHAR` for bio and `TEXT` for blog body?
6. What is PostgreSQL TOAST?
7. What is Unix Epoch?
8. What are the advantages of storing timestamps as integers?
9. Why should application timestamps generally be stored in UTC?
10. What are the trade-offs between native datetime and custom date formats?

---

## 9. Upcoming Design Decisions

*To be updated as the masterclass progresses.*

- [ ] Database indexing
- [ ] Query optimization
- [ ] Pagination
- [ ] Blog publishing workflow
- [ ] API design
- [ ] Caching
- [ ] Scalability and architecture
- [ ] Practical Go implementation

**Revision principle:** Don't just memorize database types or schema structures. Understand why a particular design decision is made, what problem it solves, and what trade-offs it introduces.
