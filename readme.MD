<!-- command to create DB -->

psql -U postgres -c "CREATE DATABASE file_processor;"

<!-- COMMAND TO APPLY MIGRATION -->

psql -h localhost -U postgres -d file_processor -f migrations/001_init.sql
