import React from 'react'

const Spinner: React.FC = () => (
  <div
    className="border-4 border-white/30 border-t-white rounded-full w-9 h-9 animate-spin mx-auto my-8"
    aria-label="Loading"
  />
)

export default Spinner