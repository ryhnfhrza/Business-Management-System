import { apiGet, apiPost, apiPut } from './http.js';
import http from 'k6/http';

export function uniqueId(prefix) {
  return `${prefix}_${Date.now()}_${Math.floor(Math.random() * 1000000)}`;
}

export function seedReadFixtures(apiBase, ctx) {
  const catRes = apiPost(
    `${apiBase}/categories`,
    { name: `LoadCat ${uniqueId('c')}`, description: 'Read fixture category' },
    ctx,
  );
  if (catRes.status !== 201) {
    throw new Error(`seedReadFixtures category failed: ${catRes.status} ${catRes.body}`);
  }
  const categoryId = catRes.json().data.id;

  const productIds = [];
  for (let i = 0; i < 5; i++) {
    const prodRes = apiPost(
      `${apiBase}/products`,
      {
        name: `LoadProd ${i} ${uniqueId('p')}`,
        category_id: categoryId,
        purchase_price: 5000,
        selling_price: 12000,
        unit: 'pcs',
        minimum_stock: '2',
      },
      ctx,
    );
    if (prodRes.status !== 201) {
      throw new Error(`seedReadFixtures product failed: ${prodRes.status} ${prodRes.body}`);
    }
    productIds.push(prodRes.json().data.id);
  }

  return { categoryId, productIds };
}

export function seedPosFixtures(apiBase, ctx, productCount = 20) {
  const pmRes = apiGet(`${apiBase}/payment-methods`, ctx);
  if (pmRes.status !== 200) {
    throw new Error(`seedPosFixtures payment-methods failed: ${pmRes.status}`);
  }
  const cashMethod = pmRes.json().data.find((m) => m.code === 'CASH');
  if (!cashMethod) {
    throw new Error('CASH payment method not found');
  }

  const productIds = [];
  for (let i = 0; i < productCount; i++) {
    const prodRes = apiPost(
      `${apiBase}/products`,
      {
        name: `LoadPOS ${i} ${uniqueId('pos')}`,
        purchase_price: 4000,
        selling_price: 10000,
        unit: 'pcs',
        minimum_stock: '1',
      },
      ctx,
    );
    if (prodRes.status !== 201) {
      throw new Error(`seedPosFixtures product failed: ${prodRes.status}`);
    }
    const productId = prodRes.json().data.id;

    const stockRes = apiPost(
      `${apiBase}/inventory/stock-in`,
      {
        store_id: ctx.storeId,
        product_id: productId,
        quantity: '50000',
        notes: 'Isolated load test stock',
      },
      ctx,
    );
    if (stockRes.status !== 200) {
      throw new Error(`seedPosFixtures stock-in failed: ${stockRes.status}`);
    }
    productIds.push(productId);
  }

  return { cashMethodId: cashMethod.id, productIds };
}

export function seedRealisticDashboardFixtures(apiBase, ctx) {
  // 1. Create second branch (Store B)
  const storeBRes = apiPost(
    `${apiBase}/stores`,
    { name: `Cabang B Load ${uniqueId('sb')}`, code: `LB-${Math.floor(Math.random() * 9000 + 1000)}` },
    ctx,
  );
  if (storeBRes.status !== 201) {
    throw new Error(`seedRealisticDashboardFixtures storeB failed: ${storeBRes.status} ${storeBRes.body}`);
  }
  const storeBId = storeBRes.json().data.id;

  // 2. Payment method (CASH)
  const pmRes = apiGet(`${apiBase}/payment-methods`, ctx);
  if (pmRes.status !== 200) {
    throw new Error(`seedRealisticDashboardFixtures payment-methods failed: ${pmRes.status}`);
  }
  const cashMethod = pmRes.json().data.find((m) => m.code === 'CASH');
  if (!cashMethod) {
    throw new Error('CASH payment method not found');
  }

  // 3. Categories & products + stock in both stores
  const prodCatRes = apiPost(
    `${apiBase}/categories`,
    { name: `LoadDashCat ${uniqueId('dc')}`, description: 'Dashboard fixture category' },
    ctx,
  );
  if (prodCatRes.status !== 201) {
    throw new Error(`seedRealisticDashboardFixtures prodCat failed: ${prodCatRes.status}`);
  }
  const prodCatId = prodCatRes.json().data.id;

  const expCatNames = [`Operasional ${uniqueId('ec1')}`, `Utilitas ${uniqueId('ec2')}`];
  const expCatIds = [];
  for (const name of expCatNames) {
    const ecRes = apiPost(`${apiBase}/expense-categories`, { name }, ctx);
    if (ecRes.status !== 201) {
      throw new Error(`seedRealisticDashboardFixtures expCat failed: ${ecRes.status}`);
    }
    expCatIds.push(ecRes.json().data.id);
  }

  const productIds = [];
  for (let i = 0; i < 5; i++) {
    const pRes = apiPost(
      `${apiBase}/products`,
      {
        name: `DashProd ${i} ${uniqueId('dp')}`,
        category_id: prodCatId,
        purchase_price: 6000,
        selling_price: 15000,
        unit: 'pcs',
        minimum_stock: '5',
      },
      ctx,
    );
    if (pRes.status !== 201) {
      throw new Error(`seedRealisticDashboardFixtures product failed: ${pRes.status}`);
    }
    const pid = pRes.json().data.id;
    productIds.push(pid);

    for (const sid of [ctx.storeId, storeBId]) {
      const sRes = apiPost(
        `${apiBase}/inventory/stock-in`,
        { store_id: sid, product_id: pid, quantity: '5000', notes: 'Dashboard realistic fixture stock' },
        ctx,
      );
      if (sRes.status !== 200) {
        throw new Error(`seedRealisticDashboardFixtures stock-in failed: ${sRes.status}`);
      }
    }
  }

  // 4. 100 sales transactions (50 Store A, 50 Store B)
  for (let i = 0; i < 100; i++) {
    const sid = i % 2 === 0 ? ctx.storeId : storeBId;
    const pid = productIds[i % productIds.length];
    const saleRes = apiPost(
      `${apiBase}/pos/checkout`,
      {
        store_id: sid,
        discount_type: 'NONE',
        discount_value: '0',
        items: [{ product_id: pid, quantity: '1.000' }],
        payments: [{ payment_method_id: cashMethod.id, amount: 15000, cash_received: 15000 }],
      },
      ctx,
      { headers: { 'Idempotency-Key': uniqueId(`dash_sale_${i}`) } },
    );
    if (saleRes.status !== 201) {
      throw new Error(`seedRealisticDashboardFixtures sale ${i} failed: ${saleRes.status} ${saleRes.body}`);
    }
  }

  // 5. 30 incomes (10 Business-Level, 10 Store A, 10 Store B) across current month dates
  const now = new Date();
  const yyyyMm = `${now.getUTCFullYear()}-${String(now.getUTCMonth() + 1).padStart(2, '0')}`;
  const maxDay = Math.max(1, now.getUTCDate());
  for (let i = 0; i < 30; i++) {
    const day = String((i % maxDay) + 1).padStart(2, '0');
    const storeTarget = i < 10 ? null : i < 20 ? ctx.storeId : storeBId;
    const incRes = apiPost(
      `${apiBase}/incomes`,
      {
        store_id: storeTarget,
        amount: 25000 + i * 500,
        description: `Dash Load Income ${i}`,
        income_date: `${yyyyMm}-${day}`,
        payment_method: 'CASH',
      },
      ctx,
    );
    if (incRes.status !== 201) {
      throw new Error(`seedRealisticDashboardFixtures income ${i} failed: ${incRes.status} ${incRes.body}`);
    }
  }

  // 6. 30 expenses (10 Business-Level, 10 Store A, 10 Store B) across 2 categories
  for (let i = 0; i < 30; i++) {
    const day = String((i % maxDay) + 1).padStart(2, '0');
    const storeTarget = i < 10 ? null : i < 20 ? ctx.storeId : storeBId;
    const expRes = apiPost(
      `${apiBase}/expenses`,
      {
        store_id: storeTarget,
        category_id: expCatIds[i % expCatIds.length],
        amount: 10000 + i * 300,
        description: `Dash Load Expense ${i}`,
        expense_date: `${yyyyMm}-${day}`,
        payment_method: 'CASH',
      },
      ctx,
    );
    if (expRes.status !== 201) {
      throw new Error(`seedRealisticDashboardFixtures expense ${i} failed: ${expRes.status} ${expRes.body}`);
    }
  }

  return {
    storesCount: 2,
    storeBId,
    productsCount: productIds.length,
    salesCount: 100,
    incomesCount: 30,
    expensesCount: 30,
  };
}

export function seedRealisticFinanceFixtures(apiBase, ctx) {
  // 1. Create second branch (Store B)
  const storeBRes = apiPost(
    `${apiBase}/stores`,
    { name: `Cabang B Fin ${uniqueId('fb')}`, code: `FB-${Math.floor(Math.random() * 9000 + 1000)}` },
    ctx,
  );
  if (storeBRes.status !== 201) {
    throw new Error(`seedRealisticFinanceFixtures storeB failed: ${storeBRes.status} ${storeBRes.body}`);
  }
  const storeBId = storeBRes.json().data.id;

  // 2. Create 3 cash accounts (Business-Level, Store A, Store B)
  const createAcct = (name, storeId, openingBalance) => {
    const body = { name, account_type: 'CASH', opening_balance: openingBalance };
    if (storeId) body.store_id = storeId;
    const res = apiPost(`${apiBase}/cash-accounts`, body, ctx);
    if (res.status !== 201) {
      throw new Error(`seedRealisticFinanceFixtures account failed: ${res.status} ${res.body}`);
    }
    return res.json().data.id;
  };
  const acctPusatId = createAcct('Kas Pusat Load', null, 50000000);
  const acctAId = createAcct('Kas Cabang A Load', ctx.storeId, 20000000);
  const acctBId = createAcct('Kas Cabang B Load', storeBId, 20000000);

  // 3. Create 2 expense categories
  const expCatIds = [];
  for (const name of [`Operasional Fin ${uniqueId('ec1')}`, `Utilitas Fin ${uniqueId('ec2')}`]) {
    const ecRes = apiPost(`${apiBase}/expense-categories`, { name }, ctx);
    if (ecRes.status !== 201) {
      throw new Error(`seedRealisticFinanceFixtures expCat failed: ${ecRes.status} ${ecRes.body}`);
    }
    expCatIds.push(ecRes.json().data.id);
  }

  // 4. Create 100 incomes (34 Business-Level, 33 Store A, 33 Store B) linked to valid cash accounts
  const now = new Date();
  const yyyyMm = `${now.getUTCFullYear()}-${String(now.getUTCMonth() + 1).padStart(2, '0')}`;
  const maxDay = Math.max(1, now.getUTCDate());
  let bizIncId = '';
  let storeAIncId = '';

  for (let i = 0; i < 100; i++) {
    const day = String((i % maxDay) + 1).padStart(2, '0');
    const mod = i % 3;
    const storeTarget = mod === 0 ? null : mod === 1 ? ctx.storeId : storeBId;
    const acctTarget = mod === 0 ? acctPusatId : mod === 1 ? acctAId : acctBId;
    const incRes = apiPost(
      `${apiBase}/incomes`,
      {
        store_id: storeTarget,
        amount: 20000 + i * 100,
        description: `Fin Load Income ${i}`,
        income_date: `${yyyyMm}-${day}`,
        payment_method: 'CASH',
        cash_account_id: acctTarget,
      },
      ctx,
    );
    if (incRes.status !== 201) {
      throw new Error(`seedRealisticFinanceFixtures income ${i} failed: ${incRes.status} ${incRes.body}`);
    }
    const id = incRes.json().data.id;
    if (mod === 0 && !bizIncId) bizIncId = id;
    if (mod === 1 && !storeAIncId) storeAIncId = id;
  }

  // 5. Create 100 expenses (34 Business-Level, 33 Store A, 33 Store B) linked to valid cash accounts
  let bizExpId = '';
  let storeAExpId = '';

  for (let i = 0; i < 100; i++) {
    const day = String((i % maxDay) + 1).padStart(2, '0');
    const mod = i % 3;
    const storeTarget = mod === 0 ? null : mod === 1 ? ctx.storeId : storeBId;
    const acctTarget = mod === 0 ? acctPusatId : mod === 1 ? acctAId : acctBId;
    const expRes = apiPost(
      `${apiBase}/expenses`,
      {
        store_id: storeTarget,
        category_id: expCatIds[i % expCatIds.length],
        amount: 10000 + i * 100,
        description: `Fin Load Expense ${i}`,
        expense_date: `${yyyyMm}-${day}`,
        payment_method: 'CASH',
        cash_account_id: acctTarget,
      },
      ctx,
    );
    if (expRes.status !== 201) {
      throw new Error(`seedRealisticFinanceFixtures expense ${i} failed: ${expRes.status} ${expRes.body}`);
    }
    const id = expRes.json().data.id;
    if (mod === 0 && !bizExpId) bizExpId = id;
    if (mod === 1 && !storeAExpId) storeAExpId = id;
  }

  // 6. Create STORE_MANAGER for Store A, grant finance.view, login & change password
  const mgrEmail = `fin_mgr_${uniqueId('m')}@example.com`;
  const tempPwd = 'TempMgrPass123!';
  const newPwd = 'LoadMgrPass123!';
  const createMemRes = apiPost(
    `${apiBase}/businesses/${ctx.businessId}/members`,
    {
      name: 'Load Finance Manager',
      email: mgrEmail,
      temporary_password: tempPwd,
      role: 'STORE_MANAGER',
      store_id: ctx.storeId,
    },
    ctx,
  );
  if (createMemRes.status !== 201) {
    throw new Error(`seedRealisticFinanceFixtures create member failed: ${createMemRes.status} ${createMemRes.body}`);
  }
  const membershipId = createMemRes.json().data.membership_id;

  const permRes = apiPut(
    `${apiBase}/businesses/${ctx.businessId}/members/${membershipId}/permissions`,
    { permissions: ['finance.view'] },
    ctx,
  );
  if (permRes.status !== 200) {
    throw new Error(`seedRealisticFinanceFixtures permissions failed: ${permRes.status} ${permRes.body}`);
  }

  // Login as STORE_MANAGER using a clean cookie jar state, then restore owner cookies
  const jar = http.cookieJar();
  jar.clear(apiBase);
  const loginRes = http.post(
    `${apiBase}/auth/login`,
    JSON.stringify({ email: mgrEmail, password: tempPwd }),
    { headers: { 'Content-Type': 'application/json' }, timeout: '15s' },
  );
  if (loginRes.status !== 200) {
    throw new Error(`seedRealisticFinanceFixtures mgr login failed: ${loginRes.status} ${loginRes.body}`);
  }
  const mgrSessionCookie = loginRes.cookies?.session_id?.[0]?.value || '';
  const mgrCsrfToken = loginRes.json().data.csrf_token;

  const chgRes = http.post(
    `${apiBase}/auth/change-password`,
    JSON.stringify({
      old_password: tempPwd,
      new_password: newPwd,
      new_password_confirmation: newPwd,
    }),
    {
      headers: {
        'Content-Type': 'application/json',
        'X-CSRF-Token': mgrCsrfToken,
      },
      timeout: '15s',
    },
  );
  if (chgRes.status !== 200) {
    throw new Error(`seedRealisticFinanceFixtures mgr change-password failed: ${chgRes.status} ${chgRes.body}`);
  }

  return {
    storesCount: 2,
    storeBId,
    cashAccountsCount: 3,
    incomesCount: 100,
    expensesCount: 100,
    accountMutationsCount: 200,
    bizIncId,
    bizExpId,
    storeAIncId,
    storeAExpId,
    mgrSessionCookie,
    mgrCsrfToken,
  };
}

export function seedRealisticReportsFixtures(apiBase, ctx) {
  // 1. Create Store B
  const storeBRes = apiPost(
    `${apiBase}/stores`,
    { name: `Cabang B Rep ${uniqueId('rb')}`, code: `RB-${Math.floor(Math.random() * 9000 + 1000)}` },
    ctx,
  );
  if (storeBRes.status !== 201) {
    throw new Error(`seedRealisticReportsFixtures storeB failed: ${storeBRes.status} ${storeBRes.body}`);
  }
  const storeBId = storeBRes.json().data.id;

  // 2. Payment method CASH
  const pmRes = apiGet(`${apiBase}/payment-methods`, ctx);
  if (pmRes.status !== 200) {
    throw new Error(`seedRealisticReportsFixtures payment-methods failed: ${pmRes.status}`);
  }
  const cashMethod = pmRes.json().data.find((m) => m.code === 'CASH');
  if (!cashMethod) throw new Error('CASH payment method not found');

  // 3. Categories & 5 products + stock on Store A & B
  const prodCatRes = apiPost(
    `${apiBase}/categories`,
    { name: `RepCat ${uniqueId('rc')}`, description: 'Reports fixture category' },
    ctx,
  );
  if (prodCatRes.status !== 201) {
    throw new Error(`seedRealisticReportsFixtures prodCat failed: ${prodCatRes.status}`);
  }
  const prodCatId = prodCatRes.json().data.id;

  const expCatIds = [];
  for (const name of [`RepExpCat1 ${uniqueId('re1')}`, `RepExpCat2 ${uniqueId('re2')}`]) {
    const ecRes = apiPost(`${apiBase}/expense-categories`, { name }, ctx);
    if (ecRes.status !== 201) {
      throw new Error(`seedRealisticReportsFixtures expCat failed: ${ecRes.status}`);
    }
    expCatIds.push(ecRes.json().data.id);
  }

  const productIds = [];
  for (let i = 0; i < 5; i++) {
    const pRes = apiPost(
      `${apiBase}/products`,
      {
        name: `RepProd ${i} ${uniqueId('rp')}`,
        category_id: prodCatId,
        purchase_price: 5000,
        selling_price: 15000,
        unit: 'pcs',
        minimum_stock: '10',
      },
      ctx,
    );
    if (pRes.status !== 201) {
      throw new Error(`seedRealisticReportsFixtures product failed: ${pRes.status}`);
    }
    const pid = pRes.json().data.id;
    productIds.push(pid);

    for (const sid of [ctx.storeId, storeBId]) {
      const sRes = apiPost(
        `${apiBase}/inventory/stock-in`,
        { store_id: sid, product_id: pid, quantity: '5000', notes: 'Reports fixture stock' },
        ctx,
      );
      if (sRes.status !== 200) {
        throw new Error(`seedRealisticReportsFixtures stock-in failed: ${sRes.status}`);
      }
    }
  }

  // 4. 100 sales (50 Store A, 50 Store B)
  for (let i = 0; i < 100; i++) {
    const sid = i % 2 === 0 ? ctx.storeId : storeBId;
    const pid = productIds[i % productIds.length];
    const saleRes = apiPost(
      `${apiBase}/pos/checkout`,
      {
        store_id: sid,
        discount_type: 'NONE',
        discount_value: '0',
        items: [{ product_id: pid, quantity: '1.000' }],
        payments: [{ payment_method_id: cashMethod.id, amount: 15000, cash_received: 15000 }],
      },
      ctx,
      { headers: { 'Idempotency-Key': uniqueId(`rep_sale_${i}`) } },
    );
    if (saleRes.status !== 201) {
      throw new Error(`seedRealisticReportsFixtures sale ${i} failed: ${saleRes.status} ${saleRes.body}`);
    }
  }

  // 5. 100 incomes + 100 expenses distributed across current month dates (Business-Level, Store A, Store B)
  const now = new Date();
  const yyyyMm = `${now.getUTCFullYear()}-${String(now.getUTCMonth() + 1).padStart(2, '0')}`;
  const maxDay = Math.max(1, now.getUTCDate());
  for (let i = 0; i < 100; i++) {
    const day = String((i % maxDay) + 1).padStart(2, '0');
    const mod = i % 3;
    const storeTarget = mod === 0 ? null : mod === 1 ? ctx.storeId : storeBId;
    const incRes = apiPost(
      `${apiBase}/incomes`,
      {
        store_id: storeTarget,
        amount: 20000 + i * 100,
        description: `Rep Load Income ${i}`,
        income_date: `${yyyyMm}-${day}`,
        payment_method: 'CASH',
      },
      ctx,
    );
    if (incRes.status !== 201) {
      throw new Error(`seedRealisticReportsFixtures income ${i} failed: ${incRes.status}`);
    }

    const expRes = apiPost(
      `${apiBase}/expenses`,
      {
        store_id: storeTarget,
        category_id: expCatIds[i % expCatIds.length],
        amount: 10000 + i * 100,
        description: `Rep Load Expense ${i}`,
        expense_date: `${yyyyMm}-${day}`,
        payment_method: 'CASH',
      },
      ctx,
    );
    if (expRes.status !== 201) {
      throw new Error(`seedRealisticReportsFixtures expense ${i} failed: ${expRes.status}`);
    }
  }

  // 6. STORE_MANAGER for Store A with report.view
  const mgrEmail = `rep_mgr_${uniqueId('m')}@example.com`;
  const tempPwd = 'TempMgrPass123!';
  const newPwd = 'LoadMgrPass123!';
  const createMemRes = apiPost(
    `${apiBase}/businesses/${ctx.businessId}/members`,
    {
      name: 'Load Reports Manager',
      email: mgrEmail,
      temporary_password: tempPwd,
      role: 'STORE_MANAGER',
      store_id: ctx.storeId,
    },
    ctx,
  );
  if (createMemRes.status !== 201) {
    throw new Error(`seedRealisticReportsFixtures create member failed: ${createMemRes.status}`);
  }
  const membershipId = createMemRes.json().data.membership_id;
  const permRes = apiPut(
    `${apiBase}/businesses/${ctx.businessId}/members/${membershipId}/permissions`,
    { permissions: ['report.view'] },
    ctx,
  );
  if (permRes.status !== 200) {
    throw new Error(`seedRealisticReportsFixtures permissions failed: ${permRes.status}`);
  }

  const jar = http.cookieJar();
  jar.clear(apiBase);
  const loginRes = http.post(
    `${apiBase}/auth/login`,
    JSON.stringify({ email: mgrEmail, password: tempPwd }),
    { headers: { 'Content-Type': 'application/json' }, timeout: '15s' },
  );
  if (loginRes.status !== 200) {
    throw new Error(`seedRealisticReportsFixtures mgr login failed: ${loginRes.status}`);
  }
  const mgrSessionCookie = loginRes.cookies?.session_id?.[0]?.value || '';
  const mgrCsrfToken = loginRes.json().data.csrf_token;
  const chgRes = http.post(
    `${apiBase}/auth/change-password`,
    JSON.stringify({ old_password: tempPwd, new_password: newPwd, new_password_confirmation: newPwd }),
    { headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': mgrCsrfToken }, timeout: '15s' },
  );
  if (chgRes.status !== 200) {
    throw new Error(`seedRealisticReportsFixtures mgr change-password failed: ${chgRes.status}`);
  }

  return {
    storesCount: 2,
    storeBId,
    productsCount: productIds.length,
    salesCount: 100,
    incomesCount: 100,
    expensesCount: 100,
    mgrSessionCookie,
    mgrCsrfToken,
  };
}
