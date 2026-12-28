/* tests only flag tags that have violations */

/* set up the test data */
BEGIN;

INSERT INTO users (email, password_hash)
VALUES ('test@example.com', 'test-placeholder')
RETURNING id AS user_id \gset

INSERT INTO organizations (name)
VALUES ('Company A')
RETURNING id AS org_a \gset

INSERT INTO organizations (name)
VALUES ('Company B')
RETURNING id AS org_b \gset

/* insert valid admin membership */
INSERT INTO memberships (user_id, organization_id, role)
VALUES (:'user_id', :'org_a', 'admin');

/* insert invalid role */
SAVEPOINT test_invalid_role;

INSERT INTO memberships (user_id, organization_id, role)
VALUES (:'user_id', :'org_b', 'superadmin');

ROLLBACK TO SAVEPOINT test_invalid_role;

/* insert duplicate membership */
SAVEPOINT test_duplicate;

INSERT INTO memberships (user_id, organization_id, role)
VALUES (:'user_id', :'org_a', 'member');

ROLLBACK TO SAVEPOINT test_duplicate;

/* create project belonging to company A */
INSERT INTO projects (organization_id, name)
VALUES (:'org_a', 'Test Project')
RETURNING id AS project_id \gset

/* create cross-tenant task */
SAVEPOINT test_cross_tenant;

INSERT INTO tasks (organization_id, project_id, title)
VALUES (:'org_b', :'project_id', 'Unauthorized Task');

ROLLBACK TO SAVEPOINT test_cross_tenant;

/* create task with invalid status */
SAVEPOINT test_invalid_status;

INSERT INTO tasks (organization_id, project_id, title, status)
VALUES (:'org_a', :'project_id', 'Test Task', 'unknown');

ROLLBACK TO SAVEPOINT test_invalid_status;

/* clean up */
ROLLBACK;