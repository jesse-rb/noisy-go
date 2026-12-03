import "./App.css";
import { AppLayout } from "./components/layout/AppLayout";
import RandomImage from "./components/RandomImage";
import RandomString from "./components/RandomString";

function App() {
    return (
        <>
            <AppLayout>
                <RandomString />
                <RandomImage />
            </AppLayout>
        </>
    );
}

export default App;
