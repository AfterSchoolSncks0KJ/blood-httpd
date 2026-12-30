document.getElementById("host").textContent = location.host;
const statusLine = document.getElementById("status");

async function checkStatus() {
  const start = performance.now();
  try {
    const response = await fetch("/health", { cache: "no-store", signal: AbortSignal.timeout(5000) });
    const data = await response.json();
    if (!response.ok || data.status !== "ok") throw new Error();
    const ms = Math.round(performance.now() - start);
    statusLine.className = "ok";
    statusLine.textContent = "Online · " + ms + " ms";
  } catch {
    statusLine.textContent = "Status unavailable";
  }
}
checkStatus();
