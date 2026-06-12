// Exercício de desafio — Aggregation framework
// Agrupar notas por label e contar, ordenando da mais usada para a menos.
// Rode no mongosh ou adapte para o driver.

// Dados de exemplo:
// db.notes.insertMany([
//   { title: "a", labels: ["work", "urgent"] },
//   { title: "b", labels: ["work"] },
//   { title: "c", labels: ["personal", "urgent"] }
// ])

db.notes.aggregate([
  { $unwind: "$labels" },
  { $group: { _id: "$labels", total: { $sum: 1 } } },
  { $sort: { total: -1, _id: 1 } },
  { $project: { _id: 0, label: "$_id", total: 1 } }
])

// Desafio extra:
// 1. Filtrar apenas notas de um usuário (acrescente $match no início).
// 2. Usar $lookup para juntar com a collection users.
// 3. Criar índice em { userId: 1, labels: 1 } e comparar explain().
