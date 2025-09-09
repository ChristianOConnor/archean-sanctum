import React from 'react';
import { Routes, Route, Navigate } from 'react-router-dom';
import { NameProvider } from './contexts/NameContext';
import Home from './pages/Home'
import Display from './pages/Display'
import Details from './pages/Details'
import ProfileDetails from './pages/ProfileDetails'
import Settings from './pages/Settings';

export default function App() {
  return (
    <NameProvider>
      <Routes>
        <Route path="/" element={<Home />} />
  {/* Collections removed */}
        <Route path="/display" element={<Display />} />
  <Route path="/profile" element={<ProfileDetails />} />
        <Route path="/details" element={<Details />} />
        <Route path="*" element={<Navigate to="/" replace />} />
        <Route path="/settings" element={<Settings />} />
      </Routes>
    </NameProvider>
  );
}