import { BrowserRouter, Routes, Route } from 'react-router-dom';
import Layout from './components/Layout';
import QueryPage from './pages/QueryPage';
import UploadPage from './pages/UploadPage';
import AtomsPage from './pages/AtomsPage';
import SpacesPage from './pages/SpacesPage';

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route element={<Layout />}>
          <Route path="/" element={<QueryPage />} />
          <Route path="/upload" element={<UploadPage />} />
          <Route path="/atoms" element={<AtomsPage />} />
          <Route path="/spaces" element={<SpacesPage />} />
        </Route>
      </Routes>
    </BrowserRouter>
  );
}