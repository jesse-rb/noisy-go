import { useState } from "react";

const RandomImage = () => {
    const [srcInvalidator, setSrcInvalidator] = useState(new Date().getTime());

    const refresh = () => {
        setSrcInvalidator(new Date().getTime());
    };

    return (
        <div className="flex flex-col items-center">
            <button onClick={refresh}>refresh</button>
            <img
                className="w-full max-w-125"
                style={{ imageRendering: "pixelated" }}
                src={`/api/noisy/random_image?${srcInvalidator}`}
                alt="random pixels"
            />
        </div>
    );
};

export default RandomImage;
