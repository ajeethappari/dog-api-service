const migrationName = "1-create-name-index.js";

if (db.migrations.findOne({ _id: migrationName })) {
  print(`Migration ${migrationName} has already been applied.`);
} else {
  db.dogs.createIndex(
    { name: 1 },
    {
      name: "name_unique_ci",
      unique: true,
      collation: { locale: "en", strength: 2 }
    }
  );
  db.migrations.insertOne({ _id: migrationName, appliedAt: new Date() });
  print(`Applied migration ${migrationName}.`);
}
