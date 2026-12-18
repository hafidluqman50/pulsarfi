import { NavBar } from './NavBar';
import { PriceTicker } from './PriceTicker';
import { Footer } from './Footer';
import { GovernanceBanner } from './GovernanceBanner';

interface LayoutProps {
    children: React.ReactNode;
}

const Layout = ({ children }: LayoutProps) => {
    return (
        <div className="min-h-screen flex flex-col">
            <GovernanceBanner />
            <NavBar />
            <PriceTicker />
            <main className="flex-1">
                <div className="page-turn">{children}</div>
            </main>
            <Footer />
        </div>
    );
};

export { Layout };
