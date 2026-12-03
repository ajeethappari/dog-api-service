const migrationName = "2-import-dogs.js";
const timestamp = new Date();

db.dogs.updateMany(
  { createdAt: { $exists: false } },
  { $set: { createdAt: timestamp } }
);
db.dogs.updateMany(
  { updatedAt: { $exists: false } },
  { $set: { updatedAt: timestamp } }
);

const catalog = {
  affenpinscher: [],
  african: [],
  airedale: [],
  akita: [],
  appenzeller: [],
  basenji: [],
  beagle: [],
  bluetick: [],
  borzoi: [],
  bouvier: [],
  boxer: [],
  brabancon: [],
  briard: [],
  bulldog: ["boston", "french"],
  bullterrier: ["staffordshire"],
  cairn: [],
  chihuahua: [],
  chow: [],
  clumber: [],
  collie: ["border"],
  corgi: ["cardigan"],
  dachshund: [],
  dane: ["great"],
  deerhound: ["scottish"],
  dhole: [],
  dingo: [],
  doberman: [],
  elkhound: ["norwegian"],
  entlebucher: [],
  eskimo: [],
  germanshepherd: [],
  greyhound: ["italian"],
  groenendael: [],
  hound: ["Ibizan", "afghan", "basset", "blood", "english", "walker"],
  husky: [],
  keeshond: [],
  kelpie: [],
  komondor: [],
  kuvasz: [],
  labrador: [],
  leonberg: [],
  lhasa: [],
  malamute: [],
  malinois: [],
  maltese: [],
  mastiff: ["bull", "tibetan"],
  mexicanhairless: [],
  mountain: ["bernese", "swiss"],
  newfoundland: [],
  otterhound: [],
  papillon: [],
  pekinese: [],
  pembroke: [],
  pinscher: ["miniature"],
  pointer: ["german"],
  pomeranian: [],
  poodle: ["miniature", "standard", "toy"],
  pug: [],
  pyrenees: [],
  redbone: [],
  retriever: ["chesapeake", "curly", "flatcoated", "golden"],
  ridgeback: ["rhodesian"],
  rottweiler: [],
  saluki: [],
  samoyed: [],
  schipperke: [],
  schnauzer: ["giant", "miniature"],
  setter: ["english", "gordon", "irish"],
  sheepdog: ["english", "shetland"],
  shiba: [],
  shihtzu: [],
  spaniel: ["blenheim", "brittany", "cocker", "irish", "japanese", "sussex", "welsh"],
  springer: ["english"],
  stbernard: [],
  terrier: [
    "american", "australian", "bedlington", "border", "dandie", "fox", "irish",
    "kerryblue", "lakeland", "norfolk", "norwich", "patterdale", "scottish",
    "sealyham", "silky", "tibetan", "toy", "westhighland", "wheaten", "yorkshire"
  ],
  vizsla: [],
  weimaraner: [],
  whippet: [],
  wolfhound: ["irish"]
};

if (db.migrations.findOne({ _id: migrationName })) {
  print(`Migration ${migrationName} has already been applied.`);
} else {
  const operations = Object.entries(catalog).map(([name, subBreeds]) => ({
    updateOne: {
      filter: { name },
      update: {
        $set: { name, subBreeds },
        $setOnInsert: { createdAt: timestamp, updatedAt: timestamp }
      },
      upsert: true,
      collation: { locale: "en", strength: 2 }
    }
  }));
  const result = db.dogs.bulkWrite(operations);
  db.migrations.insertOne({ _id: migrationName, appliedAt: new Date() });
  print(`Applied migration ${migrationName}; imported ${result.upsertedCount} dogs.`);
}
