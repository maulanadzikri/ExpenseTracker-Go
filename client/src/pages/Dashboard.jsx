import { useEffect, useState } from "react";
import api from '../services/api'


function Dashboard() {
    const [summary, setSummary] = useState(null);
    const [isLoading, setIsLoading] = useState(true)

    const formatRupiah = (number) => {
        return new Intl.NumberFormat('id-ID', {
            style: 'currency',
            currency: 'IDR',
            minimumFractionDigits: 0,
        }).format(number);
    };

    const fetchSummary = async () => {
        try {
            const response = await api.get('/transactions/summary');
            setSummary(response.data.data);
        } catch (error) {
            console.error("Gagal mengambil data:", error);
        } finally {
            setIsLoading(false)
        }
    };

    useEffect(() => {
        fetchSummary();
    }, []);

    return (
        <div className="max-w-4xl mx-auto p-6 font-sans">
        <h1 className="text-3xl font-bold text-center text-gray-800 mb-8">
            Expense Tracker Dashboard
        </h1>
        
        {isLoading ? (
            <p className="text-center text-gray-500 animate-pulse">Mengambil data dari server...</p>
        ) : summary ? (
            <div className="flex flex-col md:flex-row gap-6 justify-center mt-8">
            
            {/* Card Pemasukan */}
            <div className="p-6 border border-green-200 rounded-xl min-w-[250px] text-center bg-green-50 shadow-sm transition hover:shadow-md">
                <h3 className="text-lg font-medium text-green-700 mb-2">Total Pemasukan</h3>
                <h2 className="text-2xl font-bold text-green-900">{formatRupiah(summary.total_income)}</h2>
            </div>

            {/* Card Pengeluaran */}
            <div className="p-6 border border-red-200 rounded-xl min-w-[250px] text-center bg-red-50 shadow-sm transition hover:shadow-md">
                <h3 className="text-lg font-medium text-red-700 mb-2">Total Pengeluaran</h3>
                <h2 className="text-2xl font-bold text-red-900">{formatRupiah(summary.total_outcome)}</h2>
            </div>

            {/* Card Saldo */}
            <div className="p-6 border border-blue-300 rounded-xl min-w-[250px] text-center bg-blue-100 shadow-md transition hover:shadow-lg">
                <h3 className="text-lg font-medium text-blue-800 mb-2">Saldo Saat Ini</h3>
                <h2 className="text-3xl font-extrabold text-blue-900">{formatRupiah(summary.balance)}</h2>
            </div>

            </div>
        ) : (
            <p className="text-center text-gray-500">Belum ada data transaksi.</p>
        )}
        </div>
    );
};

export default Dashboard;