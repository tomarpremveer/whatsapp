"use client"
import { useEffect } from "react"

export default function Home() {

  useEffect(() => {
    const ws = new WebSocket("ws://localhost:8080/ws?userId=123")
      ws.onopen = () => {
        ws.send("Hello from browser");
      };

      ws.onmessage = (event) => {
        console.log("Server says:", event.data);
      };
  }, [])

  return (
    <main className="container">
      <h1>WhatsApp Mini</h1>
      <p>Welcome to WhatsApp Mini</p>
    </main>
  )
}

