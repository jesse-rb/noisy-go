import { useEffect, useState } from "react";

const RandomString = () => {
    const [data, setData] = useState("");

    const get = async () => {
        const path = "/api/noisy/random_string";
        const result = await fetch(path);
        const json = await result.json();
        return json.data ?? "";
    };

    const refresh = async () => {
        const v = await get();
        setData(v);
    };

    useEffect(() => {
        const _refresh = async () => refresh();
        _refresh();
    }, []);

    return (
        <div className="flex flex-col items-center">
            <button onClick={refresh}>refresh</button>
            <p>{data}</p>
        </div>
    );
};

export default RandomString;
