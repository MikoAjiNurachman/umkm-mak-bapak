'use client';

import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import DashboardLayout from '@/components/layout/DashboardLayout';
import { reportsApi } from '@/lib/api/reports';
import { financialApi } from '@/lib/api/financial';
import { formatCurrency } from '@/lib/utils';
import { format, subDays } from 'date-fns';
import { id } from 'date-fns/locale';
import {
  BarChart,
  Bar,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
  PieChart,
  Pie,
  Cell,
} from 'recharts';
import {
  Calendar,
  TrendingUp,
  Package,
  DollarSign,
  PieChart as PieChartIcon,
  Target,
  Percent,
  TrendingDown,
} from 'lucide-react';

const COLORS = ['#d97706', '#f59e0b', '#fbbf24', '#fcd34d', '#fde68a'];

export default function ReportsPage() {
  const [dateRange, setDateRange] = useState('30');
  const [activeTab, setActiveTab] = useState('sales'); // sales, financial, cogs, bep, roi

  const startDate = subDays(new Date(), parseInt(dateRange));
  const endDate = new Date();

  const { data: salesReport } = useQuery({
    queryKey: ['salesReport', dateRange],
    queryFn: () =>
      reportsApi.getSalesReport(
        format(startDate, 'yyyy-MM-dd'),
        format(endDate, 'yyyy-MM-dd')
      ),
    refetchInterval: 5000, // Auto refresh every 5 seconds
  });

  const { data: productReport } = useQuery({
    queryKey: ['productReport', dateRange],
    queryFn: () =>
      reportsApi.getProductReport(
        format(startDate, 'yyyy-MM-dd'),
        format(endDate, 'yyyy-MM-dd')
      ),
    refetchInterval: 5000,
  });

  const { data: cogsReport } = useQuery({
    queryKey: ['cogsReport', dateRange],
    queryFn: () =>
      financialApi.getCOGS(
        format(startDate, 'yyyy-MM-dd'),
        format(endDate, 'yyyy-MM-dd')
      ),
    enabled: activeTab === 'cogs' || activeTab === 'financial',
    refetchInterval: 5000,
  });

  const { data: bepReport } = useQuery({
    queryKey: ['bepReport', dateRange],
    queryFn: () =>
      financialApi.getBEP(
        format(startDate, 'yyyy-MM-dd'),
        format(endDate, 'yyyy-MM-dd')
      ),
    enabled: activeTab === 'bep' || activeTab === 'financial',
    refetchInterval: 5000,
  });

  const { data: roiReport } = useQuery({
    queryKey: ['roiReport', dateRange],
    queryFn: () =>
      financialApi.getROI(
        format(startDate, 'yyyy-MM-dd'),
        format(endDate, 'yyyy-MM-dd')
      ),
    enabled: activeTab === 'roi' || activeTab === 'financial',
    refetchInterval: 5000,
  });

  const { data: financialSummary } = useQuery({
    queryKey: ['financialSummary', dateRange],
    queryFn: () =>
      financialApi.getFinancialSummary(
        format(startDate, 'yyyy-MM-dd'),
        format(endDate, 'yyyy-MM-dd')
      ),
    enabled: activeTab === 'financial',
    refetchInterval: 5000,
  });

  const chartData = salesReport?.daily_data?.slice(-7).map((d) => ({
    name: format(new Date(d.date), 'dd MMM', { locale: id }),
    sales: d.total_sales,
    profit: d.total_profit,
  })) || [];

  const pieData = productReport?.top_products?.slice(0, 5).map((p) => ({
    name: p.product_name,
    value: p.total_sales,
  })) || [];

  const tabs = [
    { id: 'sales', label: 'Penjualan', icon: TrendingUp },
    { id: 'financial', label: 'Ringkasan Finansial', icon: DollarSign },
    { id: 'cogs', label: 'COGS', icon: PieChartIcon },
    { id: 'bep', label: 'BEP Analysis', icon: Target },
    { id: 'roi', label: 'ROI', icon: Percent },
  ];

  return (
    <DashboardLayout>
      <div className="space-y-6">
        <div className="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4">
          <div>
            <h1 className="text-2xl font-bold text-gray-900 dark:text-white">Laporan & Analisis</h1>
            <p className="text-gray-500 dark:text-gray-400">Analisis penjualan, COGS, BEP, dan ROI</p>
          </div>
          <div className="flex items-center gap-2">
            <Calendar className="text-gray-400 dark:text-gray-500" size={20} />
            <select
              value={dateRange}
              onChange={(e) => setDateRange(e.target.value)}
              className="px-4 py-2 border border-gray-300 dark:border-gray-700 rounded-lg focus:ring-2 focus:ring-primary-500 bg-white dark:bg-gray-800 text-gray-900 dark:text-white"
            >
              <option value="7">7 Hari Terakhir</option>
              <option value="30">30 Hari Terakhir</option>
              <option value="90">3 Bulan Terakhir</option>
            </select>
          </div>
        </div>

        {/* Tabs */}
        <div className="flex flex-wrap gap-2 border-b border-gray-200 dark:border-gray-700">
          {tabs.map((tab) => {
            const Icon = tab.icon;
            return (
              <button
                key={tab.id}
                onClick={() => setActiveTab(tab.id)}
                className={`flex items-center gap-2 px-4 py-3 font-medium text-sm transition-colors border-b-2 ${
                  activeTab === tab.id
                    ? 'border-primary-600 text-primary-600'
                    : 'border-transparent text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300'
                }`}
              >
                <Icon size={18} />
                {tab.label}
              </button>
            );
          })}
        </div>

        {/* Sales Tab */}
        {activeTab === 'sales' && (
          <div className="space-y-6">
            {/* Summary Cards */}
            <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
              <StatCard
                title="Total Penjualan"
                value={formatCurrency(salesReport?.total_sales || 0)}
                icon={DollarSign}
                color="green"
              />
              <StatCard
                title="Total Profit"
                value={formatCurrency(salesReport?.total_profit || 0)}
                icon={TrendingUp}
                color="blue"
              />
              <StatCard
                title="Jumlah Transaksi"
                value={salesReport?.order_count?.toString() || '0'}
                icon={Package}
                color="purple"
              />
            </div>

            <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
              <div className="bg-white dark:bg-gray-800 p-6 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
                <h2 className="text-lg font-semibold text-gray-900 dark:text-white mb-4">
                  Grafik Penjualan
                </h2>
                <div className="h-80">
                  {chartData.length > 0 ? (
                    <ResponsiveContainer width="100%" height="100%">
                      <BarChart data={chartData}>
                        <CartesianGrid strokeDasharray="3 3" stroke="#374151" />
                        <XAxis dataKey="name" stroke="#9CA3AF" />
                        <YAxis stroke="#9CA3AF" />
                        <Tooltip formatter={(value: number) => formatCurrency(value)} contentStyle={{ backgroundColor: '#1F2937', border: 'none', borderRadius: '8px' }} />
                        <Bar dataKey="sales" fill="#d97706" radius={[4, 4, 0, 0]} />
                        <Bar dataKey="profit" fill="#22c55e" radius={[4, 4, 0, 0]} />
                      </BarChart>
                    </ResponsiveContainer>
                  ) : (
                    <div className="flex items-center justify-center h-full text-gray-400 dark:text-gray-500">
                      Belum ada data
                    </div>
                  )}
                </div>
              </div>

              <div className="bg-white dark:bg-gray-800 p-6 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
                <h2 className="text-lg font-semibold text-gray-900 dark:text-white mb-4">
                  Produk Terlaris
                </h2>
                <div className="h-80">
                  {pieData.length > 0 ? (
                    <ResponsiveContainer width="100%" height="100%">
                      <PieChart>
                        <Pie
                          data={pieData}
                          cx="50%"
                          cy="50%"
                          innerRadius={60}
                          outerRadius={100}
                          paddingAngle={5}
                          dataKey="value"
                        >
                          {pieData.map((entry, index) => (
                            <Cell key={`cell-${index}`} fill={COLORS[index % COLORS.length]} />
                          ))}
                        </Pie>
                        <Tooltip formatter={(value: number) => formatCurrency(value)} contentStyle={{ backgroundColor: '#1F2937', border: 'none', borderRadius: '8px' }} />
                      </PieChart>
                    </ResponsiveContainer>
                  ) : (
                    <div className="flex items-center justify-center h-full text-gray-400 dark:text-gray-500">
                      Belum ada data
                    </div>
                  )}
                </div>
                <div className="mt-4 space-y-2">
                  {productReport?.top_products?.slice(0, 5).map((product, index) => (
                    <div key={product.product_id} className="flex items-center gap-3">
                      <div
                        className="w-3 h-3 rounded-full"
                        style={{ backgroundColor: COLORS[index % COLORS.length] }}
                      />
                      <span className="flex-1 text-sm text-gray-900 dark:text-white">{product.product_name}</span>
                      <span className="text-sm font-medium text-gray-900 dark:text-white">{product.quantity} pcs</span>
                    </div>
                  ))}
                </div>
              </div>
            </div>
          </div>
        )}

        {/* Financial Summary Tab */}
        {activeTab === 'financial' && financialSummary && (
          <div className="space-y-6">
            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
              <StatCard
                title="Total Revenue"
                value={formatCurrency(financialSummary.total_revenue)}
                icon={DollarSign}
                color="green"
              />
              <StatCard
                title="COGS"
                value={formatCurrency(financialSummary.total_cogs)}
                icon={TrendingDown}
                color="red"
              />
              <StatCard
                title="Net Profit"
                value={formatCurrency(financialSummary.net_profit)}
                icon={TrendingUp}
                color="blue"
              />
              <StatCard
                title="Profit Margin"
                value={`${financialSummary.profit_margin.toFixed(1)}%`}
                icon={Percent}
                color="purple"
              />
            </div>

            <div className="bg-white dark:bg-gray-800 p-6 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
              <h2 className="text-lg font-semibold text-gray-900 dark:text-white mb-4">Detail Finansial</h2>
              <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
                <div className="space-y-4">
                  <FinancialRow label="Total Revenue" value={formatCurrency(financialSummary.total_revenue)} />
                  <FinancialRow label="COGS" value={formatCurrency(financialSummary.total_cogs)} negative />
                  <FinancialRow label="Gross Profit" value={formatCurrency(financialSummary.gross_profit)} />
                  <FinancialRow label="Operating Costs" value={formatCurrency(financialSummary.operating_costs)} negative />
                  <div className="border-t border-gray-200 dark:border-gray-700 pt-2">
                    <FinancialRow label="Net Profit" value={formatCurrency(financialSummary.net_profit)} highlight />
                  </div>
                </div>
                <div className="space-y-4">
                  <FinancialRow label="Total Orders" value={financialSummary.total_orders.toString()} />
                  <FinancialRow label="Average Order Value" value={formatCurrency(financialSummary.average_order_value)} />
                  <FinancialRow label="Profit Margin" value={`${financialSummary.profit_margin.toFixed(2)}%`} />
                </div>
              </div>
            </div>
          </div>
        )}

        {/* COGS Tab */}
        {activeTab === 'cogs' && cogsReport && (
          <div className="space-y-6">
            <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
              <StatCard
                title="Total COGS"
                value={formatCurrency(cogsReport.total_cogs)}
                icon={TrendingDown}
                color="red"
              />
              <StatCard
                title="Gross Profit"
                value={formatCurrency(cogsReport.gross_profit)}
                icon={TrendingUp}
                color="green"
              />
              <StatCard
                title="Gross Profit Margin"
                value={`${cogsReport.gross_profit_margin.toFixed(1)}%`}
                icon={Percent}
                color="blue"
              />
            </div>

            <div className="bg-white dark:bg-gray-800 p-6 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
              <h2 className="text-lg font-semibold text-gray-900 dark:text-white mb-4">Analisis COGS</h2>
              <div className="space-y-4">
                <FinancialRow label="Total Revenue" value={formatCurrency(cogsReport.total_revenue)} />
                <FinancialRow label="Total COGS" value={formatCurrency(cogsReport.total_cogs)} negative />
                <FinancialRow label="Gross Profit" value={formatCurrency(cogsReport.gross_profit)} />
                <FinancialRow label="Gross Profit Margin" value={`${cogsReport.gross_profit_margin.toFixed(2)}%`} />
                <FinancialRow label="Avg COGS per Order" value={formatCurrency(cogsReport.avg_cogs_per_order)} />
              </div>
            </div>
          </div>
        )}

        {/* BEP Tab */}
        {activeTab === 'bep' && bepReport && (
          <div className="space-y-6">
            <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
              <StatCard
                title="BEP (Unit)"
                value={bepReport.bep_units.toFixed(0)}
                icon={Target}
                color="orange"
              />
              <StatCard
                title="BEP (Revenue)"
                value={formatCurrency(bepReport.bep_revenue)}
                icon={DollarSign}
                color="orange"
              />
              <StatCard
                title="Margin of Safety"
                value={`${bepReport.margin_of_safety.toFixed(1)}%`}
                icon={Percent}
                color={bepReport.is_profitable ? 'green' : 'red'}
              />
            </div>

            <div className="bg-white dark:bg-gray-800 p-6 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
              <h2 className="text-lg font-semibold text-gray-900 dark:text-white mb-4">Break Even Point Analysis</h2>
              <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
                <div className="space-y-4">
                  <FinancialRow label="Fixed Costs" value={formatCurrency(bepReport.fixed_costs)} />
                  <FinancialRow label="Variable Cost/Unit" value={formatCurrency(bepReport.variable_cost_per_unit)} />
                  <FinancialRow label="Selling Price/Unit" value={formatCurrency(bepReport.selling_price_per_unit)} />
                  <div className="border-t border-gray-200 dark:border-gray-700 pt-2">
                    <FinancialRow label="BEP (Units)" value={bepReport.bep_units.toFixed(0)} highlight />
                    <FinancialRow label="BEP (Revenue)" value={formatCurrency(bepReport.bep_revenue)} highlight />
                  </div>
                </div>
                <div className="space-y-4">
                  <FinancialRow label="Current Sales" value={formatCurrency(bepReport.current_sales)} />
                  <FinancialRow label="Current Units" value={bepReport.current_units.toString()} />
                  <FinancialRow label="Margin of Safety" value={`${bepReport.margin_of_safety.toFixed(2)}%`} />
                  <div className={`p-4 rounded-lg ${bepReport.is_profitable ? 'bg-green-50 dark:bg-green-900/30 text-green-700 dark:text-green-400' : 'bg-red-50 dark:bg-red-900/30 text-red-700 dark:text-red-400'}`}>
                    <p className="font-medium">
                      Status: {bepReport.is_profitable ? '✅ Sudah Profit' : '⚠️ Belum BEP'}
                    </p>
                  </div>
                </div>
              </div>
            </div>
          </div>
        )}

        {/* ROI Tab */}
        {activeTab === 'roi' && roiReport && (
          <div className="space-y-6">
            <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
              <StatCard
                title="ROI"
                value={`${roiReport.roi.toFixed(1)}%`}
                icon={Percent}
                color={roiReport.roi > 0 ? 'green' : 'red'}
              />
              <StatCard
                title="Net Profit"
                value={formatCurrency(roiReport.net_profit)}
                icon={TrendingUp}
                color="blue"
              />
              <StatCard
                title="Payback Period"
                value={`${roiReport.payback_period.toFixed(0)} hari`}
                icon={Calendar}
                color="purple"
              />
            </div>

            <div className="bg-white dark:bg-gray-800 p-6 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
              <h2 className="text-lg font-semibold text-gray-900 dark:text-white mb-4">Return on Investment Analysis</h2>
              <div className="space-y-4">
                <FinancialRow label="Investment" value={formatCurrency(roiReport.investment)} />
                <FinancialRow label="Net Profit" value={formatCurrency(roiReport.net_profit)} />
                <FinancialRow label="ROI" value={`${roiReport.roi.toFixed(2)}%`} highlight />
                <FinancialRow label="ROI per Day" value={`${roiReport.roi_per_day.toFixed(2)}%`} />
                <FinancialRow label="Payback Period" value={`${roiReport.payback_period.toFixed(0)} hari`} />
              </div>
            </div>
          </div>
        )}
      </div>
    </DashboardLayout>
  );
}

function StatCard({
  title,
  value,
  icon: Icon,
  color = 'gray',
}: {
  title: string;
  value: string;
  icon: React.ElementType;
  color?: 'green' | 'blue' | 'purple' | 'red' | 'orange' | 'gray';
}) {
  const colorClasses = {
    green: 'bg-green-100 dark:bg-green-900/30 text-green-600 dark:text-green-400',
    blue: 'bg-blue-100 dark:bg-blue-900/30 text-blue-600 dark:text-blue-400',
    purple: 'bg-purple-100 dark:bg-purple-900/30 text-purple-600 dark:text-purple-400',
    red: 'bg-red-100 dark:bg-red-900/30 text-red-600 dark:text-red-400',
    orange: 'bg-orange-100 dark:bg-orange-900/30 text-orange-600 dark:text-orange-400',
    gray: 'bg-gray-100 dark:bg-gray-700 text-gray-600 dark:text-gray-400',
  };

  return (
    <div className="bg-white dark:bg-gray-800 p-6 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
      <div className="flex items-center gap-4">
        <div className={`w-12 h-12 rounded-lg flex items-center justify-center ${colorClasses[color]}`}>
          <Icon className="w-6 h-6" />
        </div>
        <div>
          <p className="text-sm text-gray-500 dark:text-gray-400">{title}</p>
          <p className="text-2xl font-bold text-gray-900 dark:text-white">{value}</p>
        </div>
      </div>
    </div>
  );
}

function FinancialRow({
  label,
  value,
  negative,
  highlight,
}: {
  label: string;
  value: string;
  negative?: boolean;
  highlight?: boolean;
}) {
  return (
    <div className="flex justify-between items-center py-2">
      <span className="text-gray-600 dark:text-gray-400">{label}</span>
      <span className={`font-medium ${
        highlight ? 'text-lg text-primary-600 dark:text-primary-400' : negative ? 'text-red-600 dark:text-red-400' : 'text-gray-900 dark:text-white'
      }`}>
        {negative && '- '}{value}
      </span>
    </div>
  );
}
