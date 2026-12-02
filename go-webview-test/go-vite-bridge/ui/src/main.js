const inputEl = document.getElementById("txtInput");
const btnHello = document.getElementById("btnHello");
const btnTask = document.getElementById("btnTask");
const btnClear = document.getElementById("btnClear");
const logBox = document.getElementById("logBox");

function appendLog(line) {
    const time = new Date().toLocaleTimeString("vi-VN");
    logBox.textContent += `\n[${time}] ${line}`;
}

btnClear.addEventListener("click", () => {
    logBox.textContent = "Đã xóa log.";
});

btnHello.addEventListener("click", async () => {
    if (typeof window.helloBridge !== "function") {
        appendLog("LỖI: Không thấy window.helloBridge (hãy mở trang trong cửa sổ Go WebView).");
        return;
    }
    try {
        const res = await window.helloBridge(inputEl.value);
        appendLog(res);
    } catch (err) {
        appendLog("Lỗi helloBridge: " + (err?.message || err));
    }
});

btnTask.addEventListener("click", async () => {
    if (typeof window.runTaskTest !== "function") {
        appendLog("LỖI: Không thấy window.runTaskTest.");
        return;
    }
    appendLog("Đang chạy runTaskTest (800ms)...");
    try {
        const res = await window.runTaskTest(inputEl.value);
        appendLog(res);
    } catch (err) {
        appendLog("Lỗi từ Go: " + (err?.message || err));
    }
});