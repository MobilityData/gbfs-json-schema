// quicktype ignores "patternProperties", so objects keyed by a pattern (for
// example the language keys of gbfs.json v2.3 "data") become empty interfaces.
// This script prints a copy of a schema where an object whose only keys come
// from a single "patternProperties" entry uses that entry as
// "additionalProperties" instead, which quicktype turns into a map type.
// Usage: node pattern_properties_to_map.js <schema.json>

const fs = require("fs");

function convert(node) {
  if (Array.isArray(node)) {
    return node.map(convert);
  }
  if (node === null || typeof node !== "object") {
    return node;
  }
  const result = {};
  for (const [key, value] of Object.entries(node)) {
    result[key] = convert(value);
  }
  const patterns = result.patternProperties;
  if (
    patterns &&
    typeof patterns === "object" &&
    Object.keys(patterns).length === 1 &&
    !result.properties &&
    (result.additionalProperties === undefined ||
      result.additionalProperties === false)
  ) {
    result.additionalProperties = Object.values(patterns)[0];
    delete result.patternProperties;
  }
  return result;
}

const schema = JSON.parse(fs.readFileSync(process.argv[2], "utf8"));
process.stdout.write(JSON.stringify(convert(schema), null, 2) + "\n");
