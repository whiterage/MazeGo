let currentMaze = null, currentPath = null, startPoint = null, endPoint = null
const SIZE = 500

const canvas = document.getElementById('mazeCanvas')
const ctx = canvas.getContext('2d')

async function loadMaze() {
  const file = document.getElementById('fileInput').files[0]
  if (!file) return
  const form = new FormData()
  form.append('file', file)
  const res = await fetch('/api/maze/load', { method: 'POST', body: form })
  if (!res.ok) return alert('Failed to load maze')
  setMaze(await res.json())
}

async function generateMaze() {
  const rows = Number(document.getElementById('rowsInput').value)
  const cols = Number(document.getElementById('colsInput').value)
  const res = await fetch('/api/maze/generate', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ rows, cols })
  })
  if (!res.ok) return alert('Failed to generate maze')
  setMaze(await res.json())
}

async function solveMaze() {
  if (!currentMaze || !startPoint || !endPoint) return alert('Choose start and end points')
  const res = await fetch('/api/maze/solve', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ maze: currentMaze, start: startPoint, end: endPoint })
  })
  if (!res.ok) return alert('Failed to solve maze')
  currentPath = (await res.json()).path
  redraw()
}

function setMaze(maze) {
  currentMaze = maze
  currentPath = startPoint = endPoint = null
  redraw()
}

function redraw() {
  if (!currentMaze) return
  const { rows, cols, right, bottom } = currentMaze
  const cw = SIZE / cols, ch = SIZE / rows
  ctx.clearRect(0, 0, SIZE, SIZE)
  ctx.fillStyle = 'white'
  ctx.fillRect(0, 0, SIZE, SIZE)
  ctx.strokeStyle = 'black'
  ctx.lineWidth = 2
  ctx.strokeRect(0, 0, SIZE, SIZE)

  for (let r = 0; r < rows; r++) {
    for (let c = 0; c < cols; c++) {
      const x = c * cw, y = r * ch
      if (right[r][c]) line(x + cw, y, x + cw, y + ch)
      if (bottom[r][c]) line(x, y + ch, x + cw, y + ch)
    }
  }

  if (currentPath) {
    ctx.strokeStyle = 'red'
    ctx.beginPath()
    currentPath.forEach(({ row, col }, i) => {
      const x = col * cw + cw / 2, y = row * ch + ch / 2
      i === 0 ? ctx.moveTo(x, y) : ctx.lineTo(x, y)
    })
    ctx.stroke()
  }

  if (startPoint) dot(startPoint, 'gray')
  if (endPoint) dot(endPoint, 'black')
}

function line(x1, y1, x2, y2) {
  ctx.beginPath(); ctx.moveTo(x1, y1); ctx.lineTo(x2, y2); ctx.stroke()
}

function dot({ row, col }, color) {
  const cw = SIZE / currentMaze.cols, ch = SIZE / currentMaze.rows
  ctx.fillStyle = color
  ctx.beginPath()
  ctx.arc(col * cw + cw / 2, row * ch + ch / 2, Math.min(cw, ch) / 4, 0, Math.PI * 2)
  ctx.fill()
}

canvas.addEventListener('click', e => {
  if (!currentMaze) return
  const { left, top } = canvas.getBoundingClientRect()
  const col = Math.floor((e.clientX - left) / (SIZE / currentMaze.cols))
  const row = Math.floor((e.clientY - top) / (SIZE / currentMaze.rows))

  if (!startPoint) startPoint = { row, col }
  else if (!endPoint) endPoint = { row, col }
  else { startPoint = { row, col }; endPoint = currentPath = null }

  redraw()
})