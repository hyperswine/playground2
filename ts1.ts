// @ts-nocheck

import { readFileSync } from "node:fs"

// technically all [] arrays in JS are just objects with indices, and growable and shrinkable auto

type IdCount = { id: number; count: number }

// readonly used for const params
function topN(ids: readonly number[], n: number): IdCount[] {
  const counts = new Map<number, number>() // still have to specify generic params

  for (const id of ids) {
    counts.set(id, (counts.get(id) ?? 0) + 1) // basically counts[id] += 1
  }

  // sort descending order, return first n (slice)
  return [...counts].map(([id, count]) => ({ id, count })).sort((a, b) => b.count - a.count || a.id - b.id).slice(0, n)
}

// multiply elements of array
const product = (entries: readonly IdCount[]): number => entries.reduce((acc, { id }) => acc * id, 1)

function parseIds(text: string): number[] {
  return text.split("\n").map(line => line.trim()).filter(line => line !== "").map((line, i) => {
    const n = Number(line)
    if (!Number.isInteger(n)) {
      throw new Error(`d1.txt:${i + 1}: not an integer:${JSON.stringify(line)}`)
    }
    return n
  })
}


const sample = [57, 57, 55, 57, 76, 78, 57, 45, 43, 78, 43, 76, 43, 78, 57, 45, 57, 76, 43, 43, 76]
const sampleTop = topN(sample, 3)
console.log("Sample top three:", sampleTop)
console.log("Sample answer:", product(sampleTop))

const top = topN(parseIds(readFileSync("data/d1.txt", "utf8")), 3)
console.log("Top three:", top, "answer:", product(top))
