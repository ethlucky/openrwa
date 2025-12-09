import axios from 'axios';

export const API_BASE_URL = 'http://localhost:8080'; // Adjust if backend port differs

const api = axios.create({
    baseURL: API_BASE_URL,
});

export interface Asset {
    id: number;
    name: string;
    description: string;
    symbol: string;
    location: string;
    asset_type: string;
    token_address: string;
    owner_address: string;
    spv_name: string;
    spv_reg_no: string;
    status: string;
    admin_notes: string;
    custodian_notes: string;
    attestation_url: string;
    attestation_hash: string;
    verified_at: string;
    reviewed_at: string;
    deployed_at: string;
    issuer_signature: string;
    document_hashes: Record<string, string>;
    arweave_tx_id: string;
    start_date: string;
    end_date: string;
    min_investment: string;
    max_investment: string;
    payment_token: string;
    chain_id: number;
    sales_status: string;
    projected_apy: number;
    distribution_freq: string;
    sqft: number;
    beds: number;
    baths: number;
    year_built: number;
    lot_size: number;
    occupancy_rate: string;
    tenant_profile: string;
    property_manager: string;
    purchase_price: number;
    renovation_reserve: number;
    operating_reserve: number;
    admin_fee: number;
    annual_rent: number;
    annual_expenses: number;
    images: string[];
    documents: string[];
    created_at: string;
    updated_at: string;
    tokenomics?: Tokenomics;
}

export interface Tokenomics {
    id: number;
    asset_id: number;
    total_supply: string;
    nav: string;
    hard_cap: string;
    soft_cap: string;
    token_price: string;
    decimals: number;
    token_name: string;
    token_symbol: string;
}

export interface CreateAssetPayload {
    name: string;
    description: string;
    symbol?: string;
    location: string;
    assetType: string;
    ownerAddress: string;
    totalSupply?: string;
    nav?: string;
    spvName: string;
    spvRegNo: string;
    hardCap?: string;
    softCap?: string;
    tokenPrice?: string;
    decimals?: number;
    tokenName?: string;
    tokenSymbol?: string;
    issuerSignature: string;
    documentHashes: Record<string, string>;
    images: string[];
    documents: string[];
    // Property Specs
    sqft?: number;
    beds?: number;
    baths?: number;
    yearBuilt?: number;
    lotSize?: number;

    // Operational Status
    occupancyRate?: string;
    tenantProfile?: string;
    propertyManager?: string;

    // Financial Breakdown
    projectedAPY?: number;
    purchasePrice?: number;
    renovationReserve?: number;
    operatingReserve?: number;
    annualRent?: number;
    annualExpenses?: number;
    noi?: number;

    // Activity (Mocked for now as backend doesn't support this yet)
    holders_count?: number;
    recent_transactions?: {
        user: string;
        amount: number;
        time: string;
        type: 'mint';
    }[];
}

export const uploadFile = async (file: File, category: 'marketing' | 'trust' | 'sensitive', fileCategory?: string) => {
    const formData = new FormData();
    formData.append('file', file);
    formData.append('category', category);
    if (fileCategory) {
        formData.append('file_category', fileCategory);
    }

    const response = await api.post<{ url: string; filename: string; category: string; sha256_hash: string }>('/upload', formData, {
        headers: {
            'Content-Type': 'multipart/form-data',
        },
    });
    return response.data;
};

export const createAsset = async (data: CreateAssetPayload) => {
    const response = await api.post<Asset>('/assets', data);
    return response.data;
};

export const createOrder = async (data: {
    assetId: string;
    amount: number;
    orderType: 'buy' | 'sell';
}) => {
    const response = await api.post('/investments', data);
    return response.data;
};

export const getOrders = async () => {
    const response = await api.get('/investments');

    return response.data;
};

export const getAssets = async () => {
    const response = await api.get<Asset[]>('/assets');
    return response.data;
};

export const getAllAssets = getAssets;

export const getMyAssets = async (ownerAddress: string) => {
    // In a real backend, we might filter by owner query param or use a specific endpoint
    // For MVP, we'll fetch all and filter client-side or assume backend filters if we pass a param
    const response = await api.get<Asset[]>(`/assets?owner=${ownerAddress}`);
    return response.data;
};

export const getAsset = async (id: string) => {
    const response = await api.get<Asset>(`/assets/${id}`);
    return response.data;
};

export interface PortfolioItem {
    asset_id: number;
    asset_name: string;
    asset_symbol: string;
    amount: string;
    value: string;
}

export const getPortfolio = async (investorAddress: string) => {
    const response = await api.get<PortfolioItem[]>(`/portfolio/${investorAddress}`);
    return response.data;
};



export const getFiles = async (category: string) => {
    const response = await api.get(`/upload/${category}`);
    return response.data;
};

export const getPresignedURL = async (fileUrl: string) => {
    try {
        // Handle relative URLs or full URLs
        const url = new URL(fileUrl.startsWith('http') ? fileUrl : `${API_BASE_URL}${fileUrl}`);
        const pathParts = url.pathname.split('/').filter(p => p);

        // Expected format: /bucket/filename
        if (pathParts.length < 2) {
            console.error("Invalid URL format for presigned URL:", fileUrl);
            return fileUrl;
        }

        const bucket = pathParts[0];
        const filename = pathParts.slice(1).join('/');

        const response = await api.get<{ url: string }>(`/upload/presigned/${bucket}/${filename}`);
        return response.data.url;
    } catch (error) {
        console.error("Failed to get presigned URL:", error);
        return fileUrl;
    }
};

export const updateAsset = async (id: number, data: {
    name: string;
    description: string;
    symbol?: string;
    location: string;
    assetType: string;
    total_supply?: string;
    nav?: string;
    spv_name: string;
    spv_reg_no: string;
    hard_cap?: string;
    soft_cap?: string;
    token_price?: string;
    decimals?: number;
    token_name?: string;
    token_symbol?: string;
    images: string[];
    documents: string[];
    documentHashes: Record<string, string>;
    // Property Specs
    sqft?: number;
    beds?: number;
    baths?: number;
    yearBuilt?: number;
    lotSize?: number;
    // Operations
    occupancyRate?: string;
    tenantProfile?: string;
    propertyManager?: string;
    // Financials
    projectedAPY?: number;
    purchasePrice?: number;
    renovationReserve?: number;
    operatingReserve?: number;
    annualRent?: number;
    annualExpenses?: number;
}) => {
    const response = await api.put(`/assets/${id}`, {
        ...data,
        asset_type: data.assetType, // Map camelCase to snake_case for backend
        document_hashes: JSON.stringify(data.documentHashes)
    });
    return response.data;
};

export const updateTokenomics = async (id: number, data: {
    total_supply: string;
    nav: string;
    hard_cap: string;
    soft_cap: string;
    token_price: string;
    decimals: number;
    token_name: string;
    token_symbol: string;
}) => {
    const response = await api.put(`/admin/assets/${id}/tokenomics`, data);
    return response.data;
};

export const getPendingAssets = async () => {
    const response = await api.get<Asset[]>('/assets/pending');
    return response.data;
};

export const getAssetById = async (id: number) => {
    const response = await api.get<Asset>(`/assets/${id}`);
    return response.data;
};

export const updateAssetStatus = async (id: number, status: string, adminNotes?: string) => {
    const response = await api.patch(`/assets/${id}/status`, {
        status,
        adminNotes: adminNotes || '',
    });
    return response.data;
};

export const deleteFile = async (category: string, filename: string) => {
    const response = await api.delete(`/upload/${category}/${filename}`);
    return response.data;
};

export const deleteAsset = async (id: number) => {
    const response = await api.delete(`/assets/${id}`);
    return response.data;
};

export interface PaginatedResponse<T> {
    data: T[];
    pagination: {
        page: number;
        limit: number;
        total: number;
        totalPages: number;
    };
}

export const getAssetsPaginated = async (params: {
    page?: number;
    limit?: number;
    status?: string;
    owner?: string;
    search?: string;
}) => {
    const response = await api.get<PaginatedResponse<Asset>>('/assets', { params });
    return response.data;
};

// Three-stage workflow APIs

export const adminPreliminaryReview = async (id: number, approved: boolean, notes: string) => {
    const response = await api.post(`/admin/assets/${id}/preliminary-review`, {
        approved,
        notes,
    });
    return response.data;
};

// Dividend Distribution Interface
export interface DividendDistribution {
    id: number;
    asset_id: number;
    distribution_id: number;
    title: string;
    total_amount: string;
    amount_per_token: string;
    snapshot_time: number;
    tx_hash: string;
    status: string;
    created_at: string;
}

export const getAssetDividends = async (id: number) => {
    const response = await api.get<DividendDistribution[]>(`/assets/${id}/dividends`);
    return response.data;
};

export interface DividendClaim {
    id: number;
    user_id: number;
    asset_id: number;
    distribution_id: number;
    amount: string;
    tx_hash: string;
    claimed_at: string;
    asset?: Asset;
}

export const recordDividendClaim = async (data: { userId: number, assetId: number, distributionId: number, amount: string, txHash: string }) => {
    const response = await api.post('/users/claims', data);
    return response.data;
};

export const getDividendHistory = async (userId: number) => {
    const response = await api.get<DividendClaim[]>(`/users/claims?userId=${userId}`);
    return response.data;
};

export const recordDividendDistribution = async (id: number, data: { title: string; amount: string; tx_hash: string }) => {
    const response = await api.post(`/assets/${id}/dividends`, data);
    return response.data;
};

// Merkle Proof APIs
export interface MerkleProof {
    user_address: string;
    amount: string;
    proof: string[];
    index: number;
}

export const prepareDividendDistribution = async (assetId: number, totalAmount: string) => {
    const response = await api.post<{
        merkle_root: string;
        total_amount: string;
        holder_count: number;
        allocations: { user_address: string; amount: string }[];
    }>(`/dividends/${assetId}/prepare`, { total_amount: totalAmount });
    return response.data;
};

export const getDividendProof = async (assetId: number, userAddress: string) => {
    const response = await api.get<MerkleProof>(`/dividends/${assetId}/proof/${userAddress}`);
    return response.data;
};

export const getMerkleRoot = async (assetId: number) => {
    const response = await api.get<{ merkle_root: string; holder_count: number }>(`/dividends/${assetId}/root`);
    return response.data;
};

// Escrow APIs
export interface EscrowStatus {
    status: 'not_started' | 'active' | 'soft_cap_reached' | 'finalized' | 'cancelled';
    total_raised: string;
    soft_cap: string;
    hard_cap: string;
    start_time: string;
    end_time: string;
    investor_count: number;
    progress: number;
    soft_cap_reached: boolean;
    can_finalize: boolean;
    can_refund: boolean;
}

export const getEscrowStatus = async (assetId: number) => {
    const response = await api.get<EscrowStatus>(`/escrow/${assetId}/status`);
    return response.data;
};

export const configureEscrow = async (assetId: number, config: {
    soft_cap: string;
    hard_cap: string;
    start_time: string;
    end_time: string;
    min_investment: string;
    max_investment: string;
}) => {
    const response = await api.post(`/escrow/${assetId}/configure`, config);
    return response.data;
};

export const cancelSale = async (assetId: number) => {
    const response = await api.post(`/escrow/${assetId}/cancel`);
    return response.data;
};

export const finalizeEscrowSale = async (assetId: number) => {
    const response = await api.post(`/escrow/${assetId}/finalize`);
    return response.data;
};

export const getUserEscrowDeposit = async (assetId: number, address: string) => {
    const response = await api.get<{ asset_id: number; address: string; amount: string }>(`/escrow/${assetId}/deposit/${address}`);
    return response.data;
};

// Compliance API functions
export interface ComplianceConfig {
    asset_id: number;
    restricted_countries: number[];
    max_balance: string;
}

export const getComplianceConfig = async (assetId: number): Promise<ComplianceConfig> => {
    const response = await api.get<ComplianceConfig>(`/admin/compliance/${assetId}`);
    return response.data;
};

export const setRestrictedCountries = async (assetId: number, countries: number[], action: 'add' | 'remove' = 'add') => {
    const response = await api.post(`/admin/compliance/${assetId}/countries`, {
        countries,
        action,
    });
    return response.data;
};

export const setMaxBalance = async (assetId: number, maxBalance: string) => {
    const response = await api.put(`/admin/compliance/${assetId}/max-balance`, {
        max_balance: maxBalance,
    });
    return response.data;
};

// Global country restriction (applies to all assets)
// For now, we'll apply to a default asset ID of 0 to represent global
export const setGlobalRestrictedCountries = async (countries: number[], action: 'add' | 'remove' = 'add') => {
    // Apply to all deployed assets by calling the endpoint with assetId 0 as a special "global" marker
    // Note: Backend needs to handle assetId 0 specially, or we can apply to all assets
    const response = await api.post(`/admin/compliance/0/countries`, {
        countries,
        action,
    });
    return response.data;
};

export const getPendingCustodianAssets = async () => {
    const response = await api.get<Asset[]>('/custodian/assets/pending');
    return response.data;
};

export const custodianVerify = async (id: number, attestationURL: string, hash: string, notes: string) => {
    const response = await api.post(`/custodian/assets/${id}/verify`, {
        attestationURL,
        hash,
        notes,
    });
    return response.data;
};

export const custodianReject = async (id: number, notes: string) => {
    const response = await api.post(`/custodian/assets/${id}/reject`, {
        notes,
    });
    return response.data;
};

export const adminApprove = async (id: number) => {
    const response = await api.post(`/admin/assets/${id}/approve`);
    return response.data;
};

export const adminDeploy = async (id: number) => {
    const response = await api.post(`/admin/assets/${id}/deploy`);
    return response.data; // { message, token_address, asset }
};

export const updateSalesConfig = async (id: number, data: {
    startDate: string;
    endDate: string;
    minInvestment: string;
    maxInvestment: string;
    paymentToken: string;
    chainID: number;
}) => {
    const response = await api.put(`/admin/assets/${id}/sales`, data);
    return response.data;
};

export const publishAsset = async (id: number) => {
    const response = await api.post(`/admin/assets/${id}/publish`);
    return response.data;
};

export const finalizeSale = async (id: number, amount: string, reason: string) => {
    const response = await api.post(`/admin/assets/${id}/finalize`, {
        amount,
        reason
    });
    return response.data;
};

export const pauseAsset = async (id: number) => {
    const response = await api.post(`/admin/assets/${id}/pause`);
    return response.data;
};

export const unpauseAsset = async (id: number) => {
    const response = await api.post(`/admin/assets/${id}/unpause`);
    return response.data;
};

export const getAssetBalance = async (id: number) => {
    const response = await api.get<{ balance: string }>(`/admin/assets/${id}/balance`);
    return response.data;
};

export const signDocuments = async (assetId: number, userId: number) => {
    const response = await api.post(`/investments/sign-docs`, { assetId, userId });
    return response.data;
};

export const checkSignature = async (assetId: number, userId: number) => {
    const response = await api.get<{ signed: boolean }>(`/investments/check-signature`, {
        params: { assetId, userId }
    });
    return response.data;
};

export const validateInvestment = async (assetId: number, userId: number, amount: string) => {
    const response = await api.post<{ status: string; fees: number; total_pay: number; message?: string }>('/investments/validate', {
        assetId,
        userId,
        amount
    });
    return response.data;
};

export const getInvestmentPermit = async (assetId: number, userId: number, amount: string) => {
    const response = await api.post<{ signature: string; nonce: number; deadline: number }>('/investments/permit', {
        assetId,
        userId,
        amount
    });
    return response.data;
};

export const invest = async (assetId: number, userId: number, amount: string) => {
    const response = await api.post(`/investments/mint`, { assetId, userId, amount });
    return response.data;
};

export interface User {
    id: number;
    wallet_address: string;
    email: string;
    kyc_status: string;
    kyc_verified_at?: string;
    role: string;
    total_invested?: string;
    total_earnings?: string;
}

export const getUserProfile = async (address: string) => {
    const normalizedAddress = address.toLowerCase();

    try {
        const response = await api.get<User>(`/users/${normalizedAddress}`);
        return response.data;
    } catch (error) {
        console.warn("Failed to fetch user profile, returning default", error);
        return {
            id: 0,
            wallet_address: normalizedAddress,
            email: '',
            kyc_status: 'pending',
            role: 'investor'
        };
    }
};

export const verifyKYC = async (address: string, country: number) => {
    const normalizedAddress = address.toLowerCase();
    console.log(`[KYC] Verifying KYC for ${normalizedAddress} in country ${country}`);

    // Call the actual backend API
    const response = await api.post('/users/kyc/verify', {
        address: normalizedAddress,
        country: country
    });

    return response.data;
};

// Expenses
export interface ExpenseBudget {
    id: number;
    asset_id: number;
    category: string;
    item_name: string;
    total_amount: number;
    remaining_amount: number;
    created_at: string;
    updated_at: string;
}

export interface ExpenseRequest {
    id: number
    asset_id: number
    budget_id: number
    purpose: string
    amount: number
    vendor_id: number
    vendor_name: string
    vendor_account: any // JSON
    invoice_doc_id: string
    contract_doc_id: string
    type: string
    status: 'PENDING' | 'APPROVED' | 'REJECTED' | 'PAID'
    rejection_reason?: string
    created_at: string
    updated_at: string
    budget?: ExpenseBudget
    asset?: Asset
}

export const createBudget = async (assetId: number, data: { category: string; itemName: string; totalAmount: number }) => {
    const response = await api.post<ExpenseBudget>(`/assets/${assetId}/expenses/budgets`, data);
    return response.data;
};

export const getBudgets = async (assetId: number) => {
    const response = await api.get<ExpenseBudget[]>(`/assets/${assetId}/expenses/budgets`);
    return response.data;
};

export const deleteBudget = async (assetId: number, budgetId: number) => {
    const response = await api.delete(`/assets/${assetId}/expenses/budgets/${budgetId}`);
    return response.data;
};

export const createExpenseRequest = async (assetId: number, data: {
    budget_id: number;
    purpose: string;
    amount: number;
    vendor_id: number;
    vendor_name: string;
    vendor_account: any;
    invoice_doc_id: string;
    contract_doc_id: string;
    type?: 'OPERATIONAL' | 'SETTLEMENT';
}) => {
    const response = await api.post<ExpenseRequest>(`/assets/${assetId}/expenses/requests`, data);
    return response.data;
};

export const getExpenseRequests = async (assetId: number) => {
    const response = await api.get<ExpenseRequest[]>(`/assets/${assetId}/expenses/requests`);
    return response.data;
};

export const updateExpenseRequest = async (assetId: number, requestId: number, data: {
    budget_id: number;
    purpose: string;
    amount: number;
    vendor_id: number;
    vendor_name: string;
    vendor_account: any;
    invoice_doc_id: string;
    contract_doc_id: string;
    type?: 'OPERATIONAL' | 'SETTLEMENT';
}) => {
    const response = await api.put(`/assets/${assetId}/expenses/requests/${requestId}`, data);
    return response.data;
};

export const getPendingExpenseRequests = async () => {
    const response = await api.get<ExpenseRequest[]>('/custodian/expenses/pending');
    return response.data;
};

export const getExpenseRequestsPaginated = async (params: {
    page?: number;
    limit?: number;
    status?: string;
    search?: string;
    assetName?: string;
    startDate?: string;
    endDate?: string;
}) => {
    const response = await api.get<PaginatedResponse<ExpenseRequest>>('/custodian/expenses', { params });
    return response.data;
};

export const approveExpenseRequest = async (requestId: number) => {
    const response = await api.post(`/custodian/expenses/requests/${requestId}/approve`);
    return response.data;
};

export const rejectExpenseRequest = async (id: number, reason: string = "") => {
    const response = await api.post(`/custodian/expenses/requests/${id}/reject`, { reason });
    return response.data;
};

export default api;
export interface AssetVendor {
    id: number
    asset_id: number
    name: string
    bank_name: string
    account_number: string
    routing_number: string
    created_at: string
}

export const createVendor = async (assetId: number, data: Omit<AssetVendor, 'id' | 'asset_id' | 'created_at'>) => {
    const response = await api.post(`/assets/${assetId}/expenses/vendors`, data)
    return response.data
}

export const getVendors = async (assetId: number) => {
    const response = await api.get<AssetVendor[]>(`/assets/${assetId}/expenses/vendors`)
    return response.data
}

export const deleteVendor = async (assetId: number, vendorId: number) => {
    const response = await api.delete(`/assets/${assetId}/expenses/vendors/${vendorId}`)
    return response.data
}

export const updateVendor = async (assetId: number, vendorId: number, data: Omit<AssetVendor, 'id' | 'asset_id' | 'created_at'>) => {
    const response = await api.put(`/assets/${assetId}/expenses/vendors/${vendorId}`, data)
    return response.data
}

export const getUsers = async () => {
    const response = await api.get('/admin/users');
    return response.data;
};

export const loginWithWallet = async (walletAddress: string) => {
    const response = await api.post('/auth/wallet-login', { wallet_address: walletAddress });
    return response.data;
};

// Blacklist API
export interface BlacklistEntry {
    id: number;
    type: 'wallet' | 'country';
    value: string;
    reason: string;
    blocked_by: string;
    created_at: string;
    updated_at: string;
}

export const getBlacklist = async (): Promise<BlacklistEntry[]> => {
    const response = await api.get('/admin/blacklist');
    return response.data;
};

export const addToBlacklist = async (value: string, reason?: string): Promise<BlacklistEntry> => {
    const response = await api.post('/admin/blacklist', { value, reason });
    return response.data;
};

export const removeFromBlacklist = async (id: number): Promise<void> => {
    await api.delete(`/admin/blacklist/${id}`);
};

export const checkBlacklist = async (value: string): Promise<{ blocked: boolean }> => {
    const response = await api.get(`/admin/blacklist/check/${value}`);
    return response.data;
};

// User management
export const freezeUser = async (address: string, reason?: string): Promise<void> => {
    await api.post(`/admin/users/${address}/freeze`, { reason });
};

export const unfreezeUser = async (address: string): Promise<void> => {
    await api.post(`/admin/users/${address}/unfreeze`);
};
