import { createMemo, createSignal, Loading } from "solid-js";
import "./app.css";
import { api } from "./api";

function App() {
  const [count, setCount] = createSignal(0);

  const data = createMemo(async () => {
    const data = await api.GET("/", { parseAs: "stream" });
    return data.response.text();
  });

  return (
    <>
      <section id="center">
        <div>
          <h1>Get started</h1>
          <p>
            Edit <code>src/App.tsx</code> and save to test <code>HMR</code>
          </p>
        </div>
        <button type="button" class="counter" onClick={() => setCount((count) => count + 1)}>
          Count is {count()}
        </button>

        <p>
          Message from server:
          <Loading fallback="loading...">{data()}</Loading>
        </p>
      </section>

      <div class="ticks"></div>

      <div class="ticks"></div>
      <section id="spacer"></section>
    </>
  );
}

export default App;
