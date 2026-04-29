import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter as Router, Routes, Route, useLocation } from 'react-router-dom';
import { AnimatePresence } from 'framer-motion';

import Projects from './view/Projects'
import Dependencies from './view/Dependencies'

import PageTransition from './components/PageTransition'

const withAnimation = (Component) => (
  <PageTransition>
    <Component />
  </PageTransition>
);

const AnimatedRoutes = () => {
  const location = useLocation();

  return (
    <AnimatePresence mode="wait">
      <Routes location={location} key={location.pathname}>
        <Route path="/" element={withAnimation(Projects)} />
        <Route path="/project/:id/dependencies" element={withAnimation(Dependencies)} />
      </Routes>
    </AnimatePresence>
  );
};

createRoot(document.getElementById('root')).render(
  <StrictMode>
    <Router>
      <AnimatedRoutes />
    </Router>
  </StrictMode>
)
