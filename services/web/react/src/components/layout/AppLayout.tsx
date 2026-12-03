import { type ReactNode } from "react";

type IProps = {
    children: ReactNode;
};

export const AppLayout = (props: IProps) => {
    return (
        <>
            <div className="text-center mb-2">
                <h1>NOISY</h1>
            </div>
            <div className="text-center">{props.children}</div>
        </>
    );
};
