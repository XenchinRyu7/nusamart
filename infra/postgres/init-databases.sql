-- Database-per-Service initialization on a shared PostgreSQL instance (ideal for single-namespace K8s)
CREATE DATABASE auth_db;
CREATE DATABASE iam_db;
CREATE DATABASE catalog_db;
CREATE DATABASE cart_db;
CREATE DATABASE order_db;
CREATE DATABASE payment_db;
CREATE DATABASE shipping_db;
