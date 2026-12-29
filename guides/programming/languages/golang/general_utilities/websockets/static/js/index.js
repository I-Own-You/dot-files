// one setup function for both chat boxes instead of two copies of everything
function setupChat(n, user, recipient) {
    const info = document.querySelector(`.conInfo${n}`)
    const input = document.querySelector(`.msgData${n}`)
    let socket

    const show = (text, color) => {
        info.textContent = text
        info.style.color = color
    }

    window[`openConnection${n}`] = () => {
        // dont leak the previous socket when clicking twice
        if (socket && socket.readyState <= WebSocket.OPEN) return

        socket = new WebSocket(`ws://${location.host}/ws?user=${user}`)
        socket.addEventListener("open", () => show("connection opened", "green"))
        socket.addEventListener("close", () => show("connection closed", "red"))
        socket.addEventListener("error", () => show("error occurred", "red"))
        socket.addEventListener("message", (event) => show(`you received a message: ${event.data}`, "yellow"))
    }

    window[`closeConnection${n}`] = () => socket?.close()

    window[`sendMessage${n}`] = () => {
        if (socket?.readyState !== WebSocket.OPEN) return
        socket.send(JSON.stringify({ userId: recipient, data: input.value }))
    }
}

setupChat(1, "user1", "user2")
setupChat(2, "user2", "user1")
