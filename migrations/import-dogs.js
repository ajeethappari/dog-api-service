const importID = "dogs-v1";

if (db.imports.findOne({ _id: importID })) {
  print("Dogs have already been imported.");
} else {
  const { createHash } = require("crypto");
  const operations = Object.entries(catalog).map(([name, subBreeds]) => ({
    updateOne: {
      // Stable seed IDs make an interrupted import safe to retry.
      filter: { _id: ObjectId(createHash("sha256").update(importID + ":" + name).digest("hex").slice(0, 24)) },
      update: { $setOnInsert: { name, subBreeds } },
      upsert: true
    }
  }));
  const result = db.dogs.bulkWrite(operations);
  db.imports.updateOne({ _id: importID }, { $setOnInsert: { completedAt: new Date() } }, { upsert: true });
  print(`Imported ${result.upsertedCount} dogs.`);
}
