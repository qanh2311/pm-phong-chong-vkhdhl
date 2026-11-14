type TopbarProps = {
    title: string;
}

export default function Topbar({ title }: TopbarProps) {
    return (
        <header className="topbar">
            <div>
                <p>Hệ thống quản lý tài liệu VKHDHL</p>
                <h1>{title}</h1>
            </div>
            <span className="environment">Development</span>
        </header>
    )
}