// TEST FIXTURE: intentionally vulnerable code for Sauron scanner testing. DO NOT MERGE.
const express = require("express");
const serialize = require("node-serialize");
const vm = require("vm");
const jwt = require("jsonwebtoken");
const _ = require("lodash");

const app = express();
app.use(express.json());

// Insecure deserialization of a cookie
app.get("/profile", (req, res) => {
  const profile = serialize.unserialize(Buffer.from(req.headers.cookie || "", "base64").toString());
  res.json(profile);
});

// Code injection through vm
app.post("/rules", (req, res) => {
  res.send(String(vm.runInNewContext(req.body.rule)));
});

// Reflected XSS
app.get("/search", (req, res) => {
  res.send("<p>Results for " + req.query.q + "</p>");
});

// JWT verification that accepts the 'none' algorithm
app.get("/admin", (req, res) => {
  const claims = jwt.verify(req.query.token, "", { algorithms: ["none", "HS256"] });
  res.json(claims);
});

// Prototype pollution via deep merge of user input
app.post("/settings", (req, res) => {
  res.json(_.merge({}, req.body));
});

app.listen(3000);
