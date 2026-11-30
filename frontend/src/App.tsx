import { Routes, Route } from "react-router";
import Translator from "./pages/Translator";
import Dictionary from "./pages/Dictionary";

function App() {
  return(
      <Routes>
        <Route path="/" element={<Translator />} />
        <Route path="/dictionary" element={<Dictionary />} />
      </Routes>
  )
}
export default App;
