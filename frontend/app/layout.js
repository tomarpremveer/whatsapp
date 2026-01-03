import './globals.css'

export const metadata = {
  title: 'WhatsApp Mini',
  description: 'A mini version of WhatsApp',
}

export default function RootLayout({ children }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  )
}

