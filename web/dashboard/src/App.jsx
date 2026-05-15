import { useEffect, useMemo, useState } from 'react';
import {
  AlertTriangle,
  BadgeCheck,
  Bell,
  Bot,
  CheckCircle2,
  Globe2,
  LayoutDashboard,
  LogOut,
  MapPin,
  MessageSquareReply,
  Shield,
  RadioTower,
  Send,
  ShieldCheck,
  Siren,
  Smartphone,
  UsersRound,
  Volume2
} from 'lucide-react';
import {
  Bar,
  BarChart,
  CartesianGrid,
  Line,
  LineChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis
} from 'recharts';

function riskLevelFromScore(score) {
  if (score >= 81) return 'critical';
  if (score >= 61) return 'high';
  if (score >= 31) return 'medium';
  return 'low';
}

const conflictCategories = [
  {
    id: 'essential_services',
    label: 'Essential services and aid access',
    description: 'Water, food, nutrition, health services, and aid registration pressure.',
    tags: ['water_access', 'food_access', 'food_insecurity', 'humanitarian_access', 'aid_registration', 'nutrition', 'health_access', 'service_disruption', 'queue_dispute']
  },
  {
    id: 'movement_displacement',
    label: 'Displacement and safe movement',
    description: 'Return routes, transit sites, flooding, transport access, and movement information.',
    tags: ['displacement', 'safe_return', 'returnee_support', 'new_arrivals', 'safe_movement', 'transport_access', 'transport_information', 'route_status', 'movement_restriction', 'flooding']
  },
  {
    id: 'resource_livelihood',
    label: 'Resource and livelihood disputes',
    description: 'Land, livestock, grazing, fishing, farmer-herder, and livelihood access disputes.',
    tags: ['resource_dispute', 'land_use_dispute', 'cattle_migration', 'cattle', 'farmer_herder', 'livestock_dispute', 'livelihood_access', 'mediation_needed']
  },
  {
    id: 'market_economic',
    label: 'Market and economic pressure',
    description: 'Market access, food prices, trader accusations, and perceived unfairness.',
    tags: ['market_tension', 'market_access', 'food_prices', 'fairness_concern', 'community_trust']
  },
  {
    id: 'protection_health',
    label: 'Protection and public health',
    description: 'Protection concerns, women safety, disease rumors, and vulnerable-group risk.',
    tags: ['protection', 'women_safety', 'vulnerable_groups', 'cholera_risk', 'water_safety', 'health_information', 'public_health_fear', 'caregiver_anxiety', 'privacy_risk']
  },
  {
    id: 'rumor_information',
    label: 'Rumor and information integrity',
    description: 'Rumor spread, conflicting updates, and cases needing verified public information.',
    tags: ['rumor', 'rumor_spread', 'verified_information', 'early_warning', 'crowd_pressure', 'rising_tension', 'crowding', 'access_risk', 'youth_mobilization', 'urgent_verification']
  }
];

function conflictCategoryFor(categories = []) {
  const normalized = new Set(categories.map((category) => category.toLowerCase()));
  return (
    conflictCategories.find((category) => category.tags.some((tag) => normalized.has(tag))) ??
    conflictCategories[conflictCategories.length - 1]
  );
}

function groupCasesByConflictCategory(items) {
  const groups = conflictCategories
    .map((category) => ({
      ...category,
      cases: items.filter((item) => item.conflictCategory?.id === category.id)
    }))
    .filter((category) => category.cases.length > 0);

  const knownIds = new Set(conflictCategories.map((category) => category.id));
  const uncategorized = items.filter((item) => !knownIds.has(item.conflictCategory?.id));
  if (uncategorized.length > 0) {
    groups.push({
      id: 'other',
      label: 'Other community signals',
      description: 'Cases that need review but do not match a primary category yet.',
      cases: uncategorized
    });
  }

  return groups;
}

function demoCase(input, index) {
  const riskLevel = riskLevelFromScore(input.riskScore);
  const urgency = riskLevel === 'critical' ? 'critical' : riskLevel === 'high' ? 'high' : riskLevel === 'medium' ? 'medium' : 'low';
  const time = input.time || `0${8 + (index % 4)}:${String(10 + index).padStart(2, '0')}`;
  const conflictCategory = input.conflictCategory || conflictCategoryFor(input.categories ?? []);
  return {
    ...input,
    conflictCategory,
    riskLevel,
    urgency,
    reporter: input.reporter || `Anonymous reporter SS-${String(index + 1).padStart(2, '0')}`,
    assignedTeam: input.assignedTeam || `${input.region} peace focal team`,
    progress: input.progress ?? (input.status === 'resolved' ? 100 : input.status === 'monitoring' ? 72 : input.status === 'in_progress' ? 45 : 18),
    timeline: [
      {
        time,
        channel: input.channel,
        label: input.channel === 'voice' ? 'Voice transcript' : 'Inbound report',
        detail: input.originalText
      },
      {
        time,
        channel: 'ai',
        label: 'AI assessment',
        detail: input.explanation
      },
      {
        time,
        channel: 'dashboard',
        label: 'Recommended response',
        detail: input.recommendedAction
      }
    ]
  };
}

const cases = [
  {
    id: 'ss_conv_000',
    publicCaseId: 'SS-2026-0100',
    channel: 'sms',
    region: 'Upper Nile',
    location: 'Malakal water distribution point',
    status: 'confirmed',
    riskScore: 91,
    summary: 'Urgent water distribution rumor is drawing a crowd and raising pressure on women and displaced families.',
    originalText: 'People at the Malakal water point heard only one block will receive water today. A crowd is forming, women are being pushed in the queue, and youth leaders are asking everyone to come now.',
    explanation: 'AI marked this critical because the report combines four escalation signals: an essential-service rumor, a crowd forming in a constrained queue, pressure on women and displaced households, and mobilizing language asking people to gather immediately. The text does not confirm violence, so the safest action is rapid verification and calm queue guidance rather than accusation.',
    recommendedAction: 'Verify the distribution plan with water committee and NGO focal points, ask trusted women and youth leaders to reduce queue pressure, and send a short neutral update by SMS and voice.',
    categories: ['water_access', 'rumor', 'crowd_pressure', 'vulnerable_groups', 'urgent_verification'],
    assignedTeam: 'Malakal water and protection focal team'
  },
  {
    id: 'ss_conv_001',
    publicCaseId: 'SS-2026-0101',
    channel: 'sms',
    region: 'Jonglei',
    location: 'Ayod river landing site',
    status: 'confirmed',
    riskScore: 79,
    summary: 'Rumor says food boats will not arrive through the Ayod river route, drawing anxious crowds.',
    originalText: 'People in Ayod are saying food boats will not come because the river route is blocked. Families are gathering near the landing site and tensions are rising.',
    explanation: 'Humanitarian access rumor plus crowding at a food route can trigger panic, mistrust, and confrontation.',
    recommendedAction: 'Verify river access with trusted aid and community focal points, then send calm guidance before the crowd grows.',
    categories: ['humanitarian_access', 'rumor', 'food_insecurity', 'rising_tension']
  },
  {
    id: 'ss_conv_002',
    publicCaseId: 'SS-2026-0102',
    channel: 'voice',
    region: 'Unity',
    location: 'Bentiu flood displacement area',
    status: 'in_progress',
    riskScore: 86,
    summary: 'Flood water has cut clinic access near Bentiu and families are arguing over limited canoe transport.',
    originalText: 'Caller says flood water has cut the path to the clinic near Bentiu. Pregnant women and children are waiting, and people are arguing about who can use the last canoe.',
    explanation: 'Health access obstruction, flooding, and vulnerable groups make this an urgent coordination and protection risk.',
    recommendedAction: 'Escalate to health and community focal points and share verified transport guidance without assigning blame.',
    categories: ['health_access', 'flooding', 'displacement', 'vulnerable_groups']
  },
  {
    id: 'ss_conv_003',
    publicCaseId: 'SS-2026-0103',
    channel: 'whatsapp',
    region: 'Upper Nile',
    location: 'Nasir access corridor',
    status: 'confirmed',
    riskScore: 82,
    summary: 'WhatsApp follow-up says a food registration rumor is moving toward possible road obstruction.',
    originalText: 'Case SS-2026-0142. The rumor about food registration is spreading. Some youth say they will block the road if their area is not included.',
    explanation: 'The report has moved from rumor to possible collective action around aid access, raising escalation risk.',
    recommendedAction: 'Ask mediators to verify registration details and issue neutral guidance through local channels.',
    categories: ['rumor_spread', 'aid_registration', 'youth_mobilization', 'access_risk']
  },
  {
    id: 'ss_conv_004',
    publicCaseId: 'SS-2026-0104',
    channel: 'telegram',
    region: 'Lakes',
    location: 'Rumbek market area',
    status: 'monitoring',
    riskScore: 67,
    summary: 'Food price pressure in Rumbek market is turning into accusations against traders.',
    originalText: 'In Rumbek market, people are accusing traders of hiding sorghum. Prices changed again this morning and the crowd is angry.',
    explanation: 'Food price pressure and accusations in a crowded market can escalate without verified information.',
    recommendedAction: 'Verify market information and share calm guidance discouraging accusations or confrontation.',
    categories: ['market_tension', 'food_prices', 'rumor', 'crowd_risk']
  },
  {
    id: 'ss_conv_005',
    publicCaseId: 'SS-2026-0105',
    channel: 'web',
    region: 'Central Equatoria',
    location: 'Juba returnee settlement',
    status: 'monitoring',
    riskScore: 54,
    summary: 'Returnee families near Juba need verified route and water point information.',
    originalText: 'Families returning near Juba are asking which route is safest and whether water points are open. They do not want to pass through an area where there were clashes last week.',
    explanation: 'This is mainly an information gap, but unsafe route advice could expose returnees to harm.',
    recommendedAction: 'Share only verified civic safety information and refer families to trusted local responders.',
    categories: ['safe_return', 'water_access', 'verified_information', 'displacement']
  },
  {
    id: 'ss_conv_006',
    publicCaseId: 'SS-2026-0106',
    channel: 'sms',
    region: 'Warrap',
    location: 'Tonj cattle migration route',
    status: 'confirmed',
    riskScore: 73,
    summary: 'Farmer-herder tension near Tonj is rising after reported crop damage.',
    originalText: 'Herders are moving cattle near Tonj and farmers say crops were damaged. Elders are trying to talk but young men are angry.',
    explanation: 'Farmer-herder tension with youth anger is a known escalation pattern requiring fast mediation.',
    recommendedAction: 'Notify trusted elders and peace committee members; discourage retaliation and rumor sharing.',
    categories: ['cattle_migration', 'land_use_dispute', 'youth_tension', 'mediation_needed']
  },
  {
    id: 'ss_conv_007',
    publicCaseId: 'SS-2026-0107',
    channel: 'voice',
    region: 'Eastern Equatoria',
    location: 'Torit water point',
    status: 'confirmed',
    riskScore: 76,
    summary: 'A water contamination rumor in Torit is affecting women collecting water.',
    originalText: 'Caller reports that people at a Torit water point are saying one group contaminated the water. Women collecting water are afraid to return.',
    explanation: 'Water contamination rumors can spread quickly and affect household safety, especially for women and children.',
    recommendedAction: 'Verify through water committee and health focal points; broadcast neutral safety guidance.',
    categories: ['water_access', 'rumor', 'public_health_fear', 'rising_tension']
  },
  {
    id: 'ss_conv_008',
    publicCaseId: 'SS-2026-0108',
    channel: 'sms',
    region: 'Upper Nile',
    location: 'Ulang market road',
    status: 'blocked',
    riskScore: 84,
    summary: 'A checkpoint rumor is causing traders to avoid the Ulang market road.',
    originalText: 'Traders say the Ulang road is unsafe today because people heard there is a new checkpoint. Motorbike riders are refusing to carry women to the market.',
    explanation: 'Mobility restrictions, rumor, and market access disruption can isolate households and deepen food insecurity.',
    recommendedAction: 'Check with neutral local contacts and share route guidance only after verification.',
    categories: ['movement_restriction', 'market_access', 'rumor', 'protection']
  },
  {
    id: 'ss_conv_009',
    publicCaseId: 'SS-2026-0109',
    channel: 'whatsapp',
    region: 'Jonglei',
    location: 'Bor cattle camp route',
    status: 'in_progress',
    riskScore: 70,
    summary: 'WhatsApp reports tension around cattle movement near Bor.',
    originalText: 'People say cattle are moving close to farms near Bor. Youth are sending messages that they should gather tonight.',
    explanation: 'Cattle movement plus youth mobilization language increases the risk of retaliation or intimidation.',
    recommendedAction: 'Engage elders and youth leaders with neutral language focused on preventing harm.',
    categories: ['cattle_migration', 'youth_mobilization', 'farmer_herder', 'early_warning']
  },
  {
    id: 'ss_conv_010',
    publicCaseId: 'SS-2026-0110',
    channel: 'voice',
    region: 'Unity',
    location: 'Rubkona borehole queue',
    status: 'monitoring',
    riskScore: 62,
    summary: 'Long borehole queues in Rubkona are creating tension between displaced households and host families.',
    originalText: 'Caller says the borehole line in Rubkona is very long. Displaced families and host families are arguing about who should fetch first.',
    explanation: 'Water scarcity and displacement pressure can create local conflict if queue rules are not clarified.',
    recommendedAction: 'Ask water committee members to confirm fair queue guidance and share it calmly.',
    categories: ['water_access', 'displacement', 'host_community_tension', 'queue_dispute']
  },
  {
    id: 'ss_conv_011',
    publicCaseId: 'SS-2026-0111',
    channel: 'telegram',
    region: 'Central Equatoria',
    location: 'Juba bus park',
    status: 'monitoring',
    riskScore: 49,
    summary: 'Travelers at a Juba bus park are seeking verified information about safe road movement.',
    originalText: 'People at the bus park are asking if the road is open. Drivers are sharing different stories and passengers are confused.',
    explanation: 'Conflicting transport information can strand civilians or push them toward unsafe routes.',
    recommendedAction: 'Share verified route status through trusted transport and community contacts.',
    categories: ['verified_information', 'transport_access', 'safe_movement']
  },
  {
    id: 'ss_conv_012',
    publicCaseId: 'SS-2026-0112',
    channel: 'sms',
    region: 'Lakes',
    location: 'Cueibet grain store',
    status: 'confirmed',
    riskScore: 71,
    summary: 'A rumor about grain being hidden in Cueibet is increasing market mistrust.',
    originalText: 'Some people in Cueibet say grain is being hidden in a store and only certain families will get it. The talk is spreading fast.',
    explanation: 'Perceived unfairness around food access can quickly create anger and targeting of traders or aid actors.',
    recommendedAction: 'Verify distribution facts and broadcast neutral information about where official updates will come from.',
    categories: ['food_access', 'rumor', 'market_tension', 'fairness_concern']
  },
  {
    id: 'ss_conv_013',
    publicCaseId: 'SS-2026-0113',
    channel: 'web',
    region: 'Western Equatoria',
    location: 'Yambio school shelter',
    status: 'in_progress',
    riskScore: 57,
    summary: 'Displaced families sheltering at a school need clarity on aid registration and safe complaint channels.',
    originalText: 'Families staying at the school in Yambio want to know if registration is real. They are afraid to give names to unknown people.',
    explanation: 'Registration uncertainty can expose displaced people to fraud, fear, or exclusion from assistance.',
    recommendedAction: 'Share verified registration contacts and remind residents not to give sensitive details to unknown actors.',
    categories: ['displacement', 'aid_registration', 'privacy_risk', 'verified_information']
  },
  {
    id: 'ss_conv_014',
    publicCaseId: 'SS-2026-0114',
    channel: 'sms',
    region: 'Northern Bahr el Ghazal',
    location: 'Aweil nutrition site',
    status: 'confirmed',
    riskScore: 66,
    summary: 'Caregivers at an Aweil nutrition site are anxious about supply delays.',
    originalText: 'Mothers at the nutrition site in Aweil heard supplies may stop next week. Some are crying and asking where to go.',
    explanation: 'Nutrition supply rumors affect vulnerable children and can create panic if not addressed quickly.',
    recommendedAction: 'Verify with health and nutrition partners and send a short update through SMS and voice.',
    categories: ['nutrition', 'health_access', 'rumor', 'caregiver_anxiety']
  },
  {
    id: 'ss_conv_015',
    publicCaseId: 'SS-2026-0115',
    channel: 'voice',
    region: 'Warrap',
    location: 'Gogrial grazing area',
    status: 'blocked',
    riskScore: 81,
    summary: 'Voice caller reports youth gathering after a grazing area dispute near Gogrial.',
    originalText: 'Caller says young men are gathering after cattle entered a grazing area near Gogrial. Elders are asking for help before night.',
    explanation: 'Youth gathering after a resource dispute indicates immediate escalation risk if mediation is delayed.',
    recommendedAction: 'Alert local peace committee contacts and ask for a calm elder-led verification meeting.',
    categories: ['resource_dispute', 'youth_tension', 'cattle', 'urgent_mediation']
  },
  {
    id: 'ss_conv_016',
    publicCaseId: 'SS-2026-0116',
    channel: 'whatsapp',
    region: 'Eastern Equatoria',
    location: 'Nimule transit point',
    status: 'monitoring',
    riskScore: 52,
    summary: 'Returnees at Nimule need verified transport and water information.',
    originalText: 'Returnees at Nimule are asking if trucks are available and where they can get clean water before continuing.',
    explanation: 'The report shows humanitarian information needs rather than direct violence, but misinformation could create unsafe movement.',
    recommendedAction: 'Share verified transit contacts and remind people to avoid unconfirmed transport offers.',
    categories: ['returnee_support', 'water_access', 'transport_information']
  },
  {
    id: 'ss_conv_017',
    publicCaseId: 'SS-2026-0117',
    channel: 'sms',
    region: 'Upper Nile',
    location: 'Malakal protection site',
    status: 'in_progress',
    riskScore: 69,
    summary: 'Households in Malakal are worried about cholera rumors and water safety.',
    originalText: 'People in the Malakal site heard cholera is spreading through one water tank. Families are avoiding the queue.',
    explanation: 'Disease rumors can reduce safe water access and intensify fear unless health information is verified.',
    recommendedAction: 'Verify with health workers and water teams, then share non-stigmatizing prevention guidance.',
    categories: ['cholera_risk', 'water_safety', 'health_information', 'rumor']
  },
  {
    id: 'ss_conv_018',
    publicCaseId: 'SS-2026-0118',
    channel: 'telegram',
    region: 'Jonglei',
    location: 'Pibor livestock market',
    status: 'confirmed',
    riskScore: 74,
    summary: 'Livestock market accusations in Pibor are creating crowd tension.',
    originalText: 'At the Pibor livestock market, people are accusing sellers of bringing stolen animals. The crowd is growing and elders are not there yet.',
    explanation: 'Accusations around livestock can escalate quickly in a crowded market without elder mediation.',
    recommendedAction: 'Ask trusted elders and market committee members to verify before any public claim is repeated.',
    categories: ['livestock_dispute', 'market_tension', 'rumor', 'elder_mediation']
  },
  {
    id: 'ss_conv_019',
    publicCaseId: 'SS-2026-0119',
    channel: 'web',
    region: 'Unity',
    location: 'Mayom flood road',
    status: 'monitoring',
    riskScore: 47,
    summary: 'Flooded road conditions near Mayom are disrupting movement and increasing uncertainty.',
    originalText: 'The road near Mayom is flooded again. Families want to know if it is safer to wait or move before the water rises more.',
    explanation: 'Flood-related route uncertainty is a safety information need that can worsen if households move on rumors.',
    recommendedAction: 'Verify road status and share simple wait-or-move guidance from trusted local contacts.',
    categories: ['flooding', 'safe_movement', 'verified_information']
  },
  {
    id: 'ss_conv_020',
    publicCaseId: 'SS-2026-0120',
    channel: 'sms',
    region: 'Central Equatoria',
    location: 'Kajo-Keji return route',
    status: 'resolved',
    riskScore: 43,
    summary: 'A return route question near Kajo-Keji was resolved with verified community guidance.',
    originalText: 'A group wants to return near Kajo-Keji tomorrow but heard the bridge is closed. They need a trusted update.',
    explanation: 'The case required verified route information and did not include immediate threat language.',
    recommendedAction: 'Share confirmed bridge status through the returnee focal point and log the resolution.',
    categories: ['safe_return', 'route_status', 'verified_information'],
    progress: 100
  },
  {
    id: 'ss_conv_021',
    publicCaseId: 'SS-2026-0121',
    channel: 'voice',
    region: 'Lakes',
    location: 'Yirol fishing landing',
    status: 'confirmed',
    riskScore: 64,
    summary: 'Fishing access dispute near Yirol may affect food and livelihoods.',
    originalText: 'Caller says two groups are arguing over who can use the fishing landing near Yirol. People depend on it for food.',
    explanation: 'Livelihood access disputes can become broader community tension when food access is already strained.',
    recommendedAction: 'Contact local mediation actors and ask for verified temporary access arrangements.',
    categories: ['livelihood_access', 'food_security', 'resource_dispute', 'mediation']
  },
  {
    id: 'ss_conv_022',
    publicCaseId: 'SS-2026-0122',
    channel: 'whatsapp',
    region: 'Western Bahr el Ghazal',
    location: 'Wau market road',
    status: 'monitoring',
    riskScore: 59,
    summary: 'Wau traders report fear after messages about road harassment.',
    originalText: 'Traders in Wau are forwarding messages that women should not use the market road today because of harassment reports.',
    explanation: 'Protection information may be valid, but forwarded messages need verification to avoid panic or unsafe route choices.',
    recommendedAction: 'Verify with women leaders and market focal points, then share practical safety guidance.',
    categories: ['protection', 'market_access', 'women_safety', 'verified_information']
  },
  {
    id: 'ss_conv_023',
    publicCaseId: 'SS-2026-0123',
    channel: 'sms',
    region: 'Upper Nile',
    location: 'Renk transit area',
    status: 'in_progress',
    riskScore: 72,
    summary: 'New arrivals in Renk are receiving conflicting aid registration information.',
    originalText: 'New arrivals in Renk heard registration will close today. People are rushing and arguing at the gate.',
    explanation: 'Registration rumor plus crowding among new arrivals can create protection and access risks.',
    recommendedAction: 'Confirm registration hours and send a calm update through SMS, WhatsApp, and local leaders.',
    categories: ['new_arrivals', 'aid_registration', 'crowding', 'rumor']
  },
  {
    id: 'ss_conv_024',
    publicCaseId: 'SS-2026-0124',
    channel: 'telegram',
    region: 'Eastern Equatoria',
    location: 'Kapoeta water yard',
    status: 'confirmed',
    riskScore: 68,
    summary: 'Water yard access in Kapoeta is being contested after a pump failure.',
    originalText: 'At the Kapoeta water yard, one pump stopped working and people are accusing the committee of favoring some families.',
    explanation: 'Water scarcity and perceived favoritism can undermine trust and trigger confrontation around essential services.',
    recommendedAction: 'Verify repair status and ask the water committee to publish clear queue guidance.',
    categories: ['water_access', 'service_disruption', 'fairness_concern', 'community_trust']
  }
].map(demoCase);

const demoUsers = [
  {
    email: 'mediator@sauti.ai',
    password: 'peace-demo',
    name: 'Demo Mediator',
    role: 'Mediator'
  },
  {
    email: 'ngo@sauti.ai',
    password: 'peace-demo',
    name: 'NGO Coordinator',
    role: 'NGO Admin'
  }
];

const initialBroadcast = {
  id: 'bc_demo_01',
  title: 'South Sudan food and water access update',
  purpose: 'Reduce harm from unverified claims about food access, water safety, and movement routes',
  region: 'Jonglei, Upper Nile, Unity',
  priority: 'high',
  language: 'en',
  status: 'draft',
  channels: ['sms', 'whatsapp', 'telegram', 'voice'],
  body:
    'Verified community focal points are checking reports about food access, water safety, and travel routes. Please avoid sharing unconfirmed claims or blaming any group. Use trusted mediators and health workers for updates.',
  voiceScript:
    'This is a community safety update. Local focal points are checking reports about food access, water safety, and travel routes. Please avoid spreading unconfirmed claims.'
};

const initialDeliveries = [
  { id: 'del_1', channel: 'sms', recipient: 'Jonglei group JO-018', status: 'queued', region: 'Jonglei' },
  { id: 'del_2', channel: 'whatsapp', recipient: 'Upper Nile group UN-022', status: 'queued', region: 'Upper Nile' },
  { id: 'del_3', channel: 'voice', recipient: 'Unity group UT-031', status: 'skipped_no_consent', region: 'Unity' },
  { id: 'del_4', channel: 'telegram', recipient: 'Central Equatoria group CE-014', status: 'queued', region: 'Central Equatoria' },
  { id: 'del_5', channel: 'sms', recipient: 'Warrap group WR-044', status: 'delivered', region: 'Warrap' }
];

const trend = [
  { hour: '08:00', reports: 8, high: 3, baseline: 5 },
  { hour: '09:00', reports: 14, high: 6, baseline: 6 },
  { hour: '10:00', reports: 19, high: 9, baseline: 7 },
  { hour: '11:00', reports: 16, high: 8, baseline: 7 },
  { hour: '12:00', reports: 21, high: 11, baseline: 8 }
];

const contextNotes = [
  { label: 'Country', value: 'South Sudan' },
  { label: 'Public context', value: 'Conflict, flooding, displacement, food insecurity, cholera risk, and constrained humanitarian access' },
  { label: 'Sources', value: 'WFP, WHO, UNHCR, OCHA public updates from 2026' }
];

const codexHighlights = [
  {
    title: 'Repository instruction following',
    detail: 'AGENTS.md guided product boundaries, safety rules, architecture, privacy defaults, endpoint naming, and done-when checks.',
    status: 'implemented'
  },
  {
    title: 'Backend implementation',
    detail: 'Codex built Go services, Chi routes, channel normalizers, report creation, conversation continuity, broadcast guards, and audit-aware flows.',
    status: 'implemented'
  },
  {
    title: 'Frontend product build',
    detail: 'Codex created the React dashboard, alerts, map, timeline, message response panel, case board, member registry, and broadcast console.',
    status: 'implemented'
  },
  {
    title: 'AI and safety design',
    detail: 'Codex kept AI outputs structured, added risk explanations, safe follow-up prompts, calm response drafting, and de-escalatory broadcast copy.',
    status: 'implemented'
  },
  {
    title: 'Real webhook demo support',
    detail: 'Codex documented and tested ngrok-ready Twilio SMS, Twilio Voice, WhatsApp Cloud API, and Telegram webhook payloads.',
    status: 'ready'
  },
  {
    title: 'Verification workflow',
    detail: 'Codex generated and ran meaningful Go tests plus dashboard build checks after implementation changes.',
    status: 'verified'
  }
];

const codexFeatureList = [
  'AGENTS.md instruction following',
  'Repository-wide codebase understanding',
  'Natural language to production code',
  'Go backend implementation',
  'React dashboard implementation',
  'Structured prompt-driven development',
  'Patch-based file editing',
  'Terminal command execution',
  'Test generation and updates',
  'CI-style verification',
  'Code review mindset',
  'Security and privacy guardrails',
  'Webhook integration testing',
  'Ngrok demo documentation',
  'Multi-channel demo scripting',
  'Skill-based workflows',
  'Parallel-agent workflow design',
  'Long-running server management',
  'Frontend build validation',
  'No-secret handling'
];

const codexWorkflow = [
  {
    phase: '1. Plan',
    artifact: 'AGENTS.md, docs, prompts',
    result: 'Converted the hackathon idea into scoped MVP tasks with safety, privacy, and channel constraints.'
  },
  {
    phase: '2. Build',
    artifact: 'Go API + React dashboard',
    result: 'Implemented omnichannel intake, AI assessment surfaces, responses, broadcasts, members, and case tracking.'
  },
  {
    phase: '3. Review',
    artifact: 'Security and safety checks',
    result: 'Checked identity masking, webhook validation, consent filtering, approval guards, and de-escalatory language.'
  },
  {
    phase: '4. Verify',
    artifact: 'Tests and builds',
    result: 'Ran backend tests and frontend production builds after changes to confirm the demo remains working.'
  }
];

const codexArtifacts = [
  'cmd/api/main.go',
  'internal/http',
  'internal/channels',
  'internal/reports',
  'internal/broadcast',
  'internal/ai',
  'web/dashboard',
  'docs/ngrok-webhooks.md',
  'docs/08-demo-script.md',
  'codex/prompts',
  'codex/skills'
];

const apiBaseURL = import.meta.env.VITE_API_BASE_URL ?? 'http://localhost:8085';

const fallbackMessages = Object.fromEntries(
  cases.map((item) => [
    item.id,
    [
      {
        id: `${item.id}_fallback`,
        direction: 'inbound',
        channel: item.channel,
        text: item.originalText,
        status: item.channel === 'voice' ? 'transcribed' : 'received',
        time: item.timeline?.[0]?.time || ''
      }
    ]
  ])
);

function mapReportToCase(item) {
  const risk = item.risk_assessment ?? {};
  const location = risk.location_mentions?.[0] || item.location_hint || item.category || 'Reported location';
  const categories = risk.categories?.length ? risk.categories : [item.category || 'community_signal'];
  const conflictCategory = conflictCategoryFor(categories);
  return {
    id: item.conversation_id,
    reportId: item.id,
    conversationId: item.conversation_id,
    publicCaseId: item.public_case_id || item.conversation_id,
    channel: item.channel,
    region: location,
    location,
    status: item.conversation_status || 'open',
    assignedTeam: item.assigned_team || '',
    progress: item.progress ?? 0,
    resolutionNote: item.resolution_note || '',
    urgency: item.urgency || 'medium',
    riskScore: risk.risk_score ?? 0,
    riskLevel: risk.risk_level || 'low',
    reporter: 'Anonymous reporter',
    summary: item.summary || item.original_text,
    originalText: item.original_text,
    explanation: risk.explanation || 'No risk explanation was returned yet.',
    categories,
    conflictCategory,
    timeline: [
      {
        time: new Date(item.created_at).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }),
        channel: item.channel,
        label: 'Inbound report',
        detail: item.original_text
      },
      {
        time: new Date(item.created_at).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }),
        channel: 'ai',
        label: 'AI assessment',
        detail: risk.explanation || item.summary
      }
    ]
  };
}

function App() {
  const [currentUser, setCurrentUser] = useState(() => {
    try {
      const stored = window.localStorage.getItem('sauti_dashboard_user');
      return stored ? JSON.parse(stored) : null;
    } catch {
      return null;
    }
  });
  const [activeView, setActiveView] = useState('overview');
  const [selectedId, setSelectedId] = useState(cases[0].id);
  const [liveCases, setLiveCases] = useState(cases);
  const [apiState, setApiState] = useState({ status: 'loading', detail: 'Loading live reports' });
  const [sentMessages, setSentMessages] = useState([]);
  const [serverMessages, setServerMessages] = useState([]);
  const [members, setMembers] = useState([]);
  const [response, setResponse] = useState(
    'Thank you for sharing. Please stay safe and avoid confrontation. Can you confirm the nearest landmark so trusted mediators can verify the report?'
  );
  const [responseStatus, setResponseStatus] = useState('draft');
  const [broadcast, setBroadcast] = useState(initialBroadcast);
  const [deliveries, setDeliveries] = useState(initialDeliveries);

  const selectedCase = liveCases.find((item) => item.id === selectedId) ?? liveCases[0] ?? cases[0];
  const highRiskCases = useMemo(
    () =>
      liveCases
        .filter((item) => item.riskScore >= 61 || item.riskLevel === 'high' || item.riskLevel === 'critical')
        .sort((a, b) => (b.riskScore ?? 0) - (a.riskScore ?? 0)),
    [liveCases]
  );
  const stats = useMemo(
    () => [
      {
        label: 'Reports',
        value: liveCases.length,
        icon: LayoutDashboard,
        tone: 'text-lagoon',
        detail: 'All channels'
      },
      {
        label: 'Alerts',
        value: liveCases.filter((item) => item.riskScore >= 61).length,
        icon: Bell,
        tone: 'text-clay',
        detail: 'High or critical'
      },
      {
        label: 'High-risk cases',
        value: highRiskCases.length,
        icon: Siren,
        tone: 'text-marigold',
        detail: 'Needs review'
      },
      {
        label: 'Broadcasts',
        value: 1,
        icon: RadioTower,
        tone: 'text-moss',
        detail: broadcast.status
      }
    ],
    [broadcast.status, highRiskCases.length, liveCases]
  );

  async function loadReports() {
    try {
      const response = await fetch(`${apiBaseURL}/api/reports`);
      if (!response.ok) {
        throw new Error('reports unavailable');
      }
      const payload = await response.json();
      const nextCases = (payload.reports ?? []).map(mapReportToCase);
      if (nextCases.length > 0) {
        setLiveCases(nextCases);
        setSelectedId((current) => (nextCases.some((item) => item.id === current) ? current : nextCases[0].id));
        setApiState({ status: 'live', detail: 'Live backend data' });
      } else {
        setLiveCases(cases);
        setApiState({ status: 'demo', detail: 'No live reports yet' });
      }
    } catch {
      setLiveCases(cases);
      setApiState({ status: 'offline', detail: 'Backend offline, showing sample data' });
    }
  }

  async function loadMembers() {
    try {
      const response = await fetch(`${apiBaseURL}/api/members`);
      if (!response.ok) {
        throw new Error('members unavailable');
      }
      const payload = await response.json();
      setMembers(payload.members ?? []);
    } catch {
      setMembers([]);
    }
  }

  useEffect(() => {
    loadReports();
    loadMembers();
    const id = window.setInterval(loadReports, 5000);
    return () => window.clearInterval(id);
  }, []);

  async function loadMessages(conversationId) {
    if (!conversationId) {
      setServerMessages([]);
      return;
    }
    try {
      const response = await fetch(`${apiBaseURL}/api/conversations/${conversationId}/messages`);
      if (!response.ok) {
        throw new Error('messages unavailable');
      }
      const payload = await response.json();
      setServerMessages(
        (payload.messages ?? []).map((message) => ({
          id: message.id,
          conversationId: message.conversation_id,
          direction: 'outbound',
          channel: message.channel,
          text: message.message,
          status: message.delivery_status,
          time: new Date(message.created_at).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
        }))
      );
    } catch {
      setServerMessages([]);
    }
  }

  useEffect(() => {
    loadMessages(selectedCase.conversationId);
  }, [selectedCase.conversationId]);

  function approveBroadcast() {
    setBroadcast((current) => ({ ...current, status: 'approved', approvedBy: 'res_demo_mediator' }));
  }

  function sendBroadcast() {
    if (broadcast.status !== 'approved') {
      return;
    }
    setBroadcast((current) => ({ ...current, status: 'sending' }));
    setDeliveries((current) =>
      current.map((delivery) =>
        delivery.status === 'queued' ? { ...delivery, status: 'sent' } : delivery
      )
    );
  }

  async function sendResponseMessage(messageText) {
    const text = messageText.trim();
    if (!text) {
      return false;
    }

    const localMessage = {
      id: `local_${Date.now()}`,
      conversationId: selectedCase.conversationId || selectedCase.id,
      direction: 'outbound',
      channel: selectedCase.channel,
      text,
      status: 'queued',
      time: new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
    };

    try {
      if (selectedCase.conversationId) {
        const apiResponse = await fetch(`${apiBaseURL}/api/conversations/${selectedCase.conversationId}/messages`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            responder_id: currentUser.email,
            channel: selectedCase.channel,
            message: text
          })
        });
        if (apiResponse.ok) {
          const saved = await apiResponse.json();
          localMessage.id = saved.id;
          localMessage.status = saved.delivery_status;
          await loadMessages(selectedCase.conversationId);
        }
      }
    } catch {
      localMessage.status = 'queued_local';
    }

    setSentMessages((current) => [...current, localMessage]);
    setResponse(text);
    setResponseStatus(localMessage.status);
    return true;
  }

  async function createIncomingMessage(input) {
    const apiResponse = await fetch(`${apiBaseURL}/api/reports`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(input)
    });
    if (!apiResponse.ok) {
      throw new Error('could not create report');
    }
    await loadReports();
  }

  async function registerMember(input) {
    const response = await fetch(`${apiBaseURL}/api/members`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(input)
    });
    if (!response.ok) {
      throw new Error('could not register member');
    }
    await loadMembers();
  }

  async function updateCaseWorkflow(conversationId, input) {
    const response = await fetch(`${apiBaseURL}/api/conversations/${conversationId}/workflow`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(input)
    });
    if (!response.ok) {
      throw new Error('could not update case workflow');
    }
    await loadReports();
  }

  function handleLogin(credentials) {
    const user = demoUsers.find(
      (item) =>
        item.email.toLowerCase() === credentials.email.trim().toLowerCase() &&
        item.password === credentials.password
    );
    if (!user) {
      return false;
    }

    const sessionUser = {
      email: user.email,
      name: user.name,
      role: user.role
    };
    window.localStorage.setItem('sauti_dashboard_user', JSON.stringify(sessionUser));
    setCurrentUser(sessionUser);
    return true;
  }

  function handleLogout() {
    window.localStorage.removeItem('sauti_dashboard_user');
    setCurrentUser(null);
  }

  if (!currentUser) {
    return <LoginScreen onLogin={handleLogin} />;
  }

  return (
    <div className="min-h-screen bg-field text-ink">
      <div className="grid min-h-screen lg:grid-cols-[260px_1fr]">
        <aside className="border-b border-ink/10 bg-white lg:border-b-0 lg:border-r">
          <div className="flex h-full flex-col px-5 py-5">
            <div className="flex items-center gap-3">
              <div className="flex h-10 w-10 items-center justify-center rounded bg-ink text-white">
                <ShieldCheck size={22} />
              </div>
              <div>
                <h1 className="text-lg font-semibold leading-tight">sauti AI</h1>
                <p className="text-xs text-ink/60">Peace coordination</p>
              </div>
            </div>

            <nav className="mt-8 grid gap-2 text-sm">
              <NavItem icon={LayoutDashboard} label="Overview" active={activeView === 'overview'} onSelect={() => setActiveView('overview')} />
              <NavItem icon={AlertTriangle} label="Alerts" active={activeView === 'alerts'} onSelect={() => setActiveView('alerts')} />
              <NavItem icon={MessageSquareReply} label="Messages" active={activeView === 'messages'} onSelect={() => setActiveView('messages')} />
              <NavItem icon={MessageSquareReply} label="Responses" active={activeView === 'responses'} onSelect={() => setActiveView('responses')} />
              <NavItem icon={BadgeCheck} label="Case board" active={activeView === 'case_board'} onSelect={() => setActiveView('case_board')} />
              <NavItem icon={RadioTower} label="Broadcasts" active={activeView === 'broadcasts'} onSelect={() => setActiveView('broadcasts')} />
              <NavItem icon={UsersRound} label="Members" active={activeView === 'members'} onSelect={() => setActiveView('members')} />
              <NavItem icon={Bot} label="Codex usage" active={activeView === 'codex'} onSelect={() => setActiveView('codex')} />
            </nav>

            <div className="mt-auto hidden border-t border-ink/10 pt-5 text-sm text-ink/70 lg:block">
              <p className="font-medium text-ink">Privacy state</p>
              <p className="mt-1">Reporter identities are masked. No raw phone numbers or chat IDs are shown.</p>
            </div>
          </div>
        </aside>

        <main className="px-4 py-5 sm:px-6 lg:px-8">
          <header className="flex flex-col gap-4 border-b border-ink/10 pb-5 lg:flex-row lg:items-center lg:justify-between">
            <div>
              <p className="text-sm font-medium text-moss">Mediator dashboard</p>
              <h2 className="mt-1 text-2xl font-semibold tracking-normal">South Sudan peace intelligence</h2>
            </div>
            <div className="flex flex-wrap gap-2">
              <StatusPill label={`${currentUser.role}: ${currentUser.name}`} tone="bg-white text-ink ring-1 ring-ink/10" />
              <StatusPill label={apiState.detail} tone={apiState.status === 'live' ? 'bg-moss text-white' : 'bg-lagoon text-white'} />
              <StatusPill label="Anonymous by default" tone="bg-white text-ink ring-1 ring-ink/10" />
              <button
                type="button"
                onClick={loadReports}
                className="inline-flex min-h-7 items-center justify-center rounded border border-ink/15 bg-white px-2 text-xs font-medium text-ink hover:bg-ink/5"
                title="Refresh reports"
              >
                Refresh
              </button>
              <button
                type="button"
                onClick={handleLogout}
                className="inline-flex min-h-7 items-center justify-center gap-1 rounded border border-ink/15 bg-white px-2 text-xs font-medium text-ink hover:bg-ink/5"
                title="Log out"
              >
                <LogOut size={13} />
                <span>Log out</span>
              </button>
            </div>
          </header>

          <section className="mt-5 grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
            {stats.map((stat) => (
              <Metric key={stat.label} stat={stat} />
            ))}
          </section>

          {activeView === 'overview' ? (
            <>
              <section className="mt-5">
                <DemoCaseSpotlight
                  title="High-risk sample cases"
                  subtitle="Critical and high demo cases with AI explanations for mediator review"
                  casesData={highRiskCases}
                  selectedId={selectedId}
                  onSelect={setSelectedId}
                  emptyText="No high-risk cases yet."
                />
              </section>

              <section className="mt-5 grid gap-5 xl:grid-cols-[1.05fr_0.95fr]">
                <LiveWarningBoard casesData={liveCases} selectedId={selectedId} onSelect={setSelectedId} apiState={apiState} />
                <AIHistoricalPanel selectedCase={selectedCase} />
              </section>

              <section className="mt-5 grid gap-5 xl:grid-cols-[1.25fr_0.75fr]">
                <div className="grid gap-5">
                  <CaseList casesData={liveCases} selectedId={selectedId} onSelect={setSelectedId} />
                  <CaseDetail selectedCase={selectedCase} response={response} setResponse={setResponse} responseStatus={responseStatus} onQueue={() => sendResponseMessage(response)} onUpdateWorkflow={updateCaseWorkflow} />
                </div>

                <div className="grid gap-5">
                  <PeaceActionPlan selectedCase={selectedCase} />
                  <MapPanel selectedCase={selectedCase} />
                  <TrendPanel />
                </div>
              </section>

              <section className="mt-5">
                <BroadcastCenter
                  broadcast={broadcast}
                  setBroadcast={setBroadcast}
                  deliveries={deliveries}
                  onApprove={approveBroadcast}
                  onSend={sendBroadcast}
                />
              </section>
            </>
          ) : null}

          {activeView === 'alerts' ? (
            <section className="mt-5 grid gap-5 xl:grid-cols-[1fr_0.9fr]">
              <CaseList casesData={liveCases.filter((item) => item.riskScore >= 61)} selectedId={selectedId} onSelect={setSelectedId} />
              <div className="grid gap-5">
                <PeaceActionPlan selectedCase={selectedCase} />
                <CaseDetail selectedCase={selectedCase} response={response} setResponse={setResponse} responseStatus={responseStatus} onQueue={() => sendResponseMessage(response)} onUpdateWorkflow={updateCaseWorkflow} />
              </div>
            </section>
          ) : null}

          {activeView === 'messages' ? (
            <section className="mt-5 grid gap-5 xl:grid-cols-[0.85fr_1.15fr]">
              <CaseList casesData={liveCases} selectedId={selectedId} onSelect={setSelectedId} />
              <MessageCenter
                selectedCase={selectedCase}
                serverMessages={serverMessages}
                sentMessages={sentMessages}
                onSend={sendResponseMessage}
                onCreateIncoming={createIncomingMessage}
              />
            </section>
          ) : null}

          {activeView === 'responses' ? (
            <section className="mt-5 grid gap-5 xl:grid-cols-[0.9fr_1.1fr]">
              <CaseList casesData={liveCases} selectedId={selectedId} onSelect={setSelectedId} />
              <CaseDetail selectedCase={selectedCase} response={response} setResponse={setResponse} responseStatus={responseStatus} onQueue={() => sendResponseMessage(response)} onUpdateWorkflow={updateCaseWorkflow} />
            </section>
          ) : null}

          {activeView === 'case_board' ? (
            <section className="mt-5">
              <CaseBoard casesData={liveCases} selectedId={selectedId} onSelect={setSelectedId} onUpdateWorkflow={updateCaseWorkflow} />
            </section>
          ) : null}

          {activeView === 'broadcasts' ? (
            <section className="mt-5 grid gap-5">
              <BroadcastCenter
                broadcast={broadcast}
                setBroadcast={setBroadcast}
                deliveries={deliveries}
                onApprove={approveBroadcast}
                onSend={sendBroadcast}
              />
              <MemberRegistry members={members} onRegister={registerMember} />
            </section>
          ) : null}

          {activeView === 'members' ? (
            <section className="mt-5">
              <MemberRegistry members={members} onRegister={registerMember} />
            </section>
          ) : null}

          {activeView === 'codex' ? (
            <section className="mt-5">
              <CodexUsagePanel />
            </section>
          ) : null}
        </main>
      </div>
    </div>
  );
}

function LoginScreen({ onLogin }) {
  const [email, setEmail] = useState('mediator@sauti.ai');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');

  function submitLogin(event) {
    event.preventDefault();
    setError('');
    const didLogin = onLogin({ email, password });
    if (!didLogin) {
      setError('Invalid dashboard login.');
    }
  }

  return (
    <main className="min-h-screen bg-field text-ink">
      <div className="grid min-h-screen lg:grid-cols-[0.9fr_1.1fr]">
        <section className="flex min-h-[42vh] flex-col justify-between bg-ink px-5 py-6 text-white sm:px-8 lg:min-h-screen">
          <div className="flex items-center gap-3">
            <div className="flex h-10 w-10 items-center justify-center rounded bg-white text-ink">
              <ShieldCheck size={22} />
            </div>
            <div>
              <h1 className="text-lg font-semibold leading-tight">sauti AI</h1>
              <p className="text-xs text-white/65">Peace coordination</p>
            </div>
          </div>

          <div className="max-w-xl py-12">
            <p className="text-sm font-medium text-marigold">Mediator access</p>
            <h2 className="mt-3 text-4xl font-semibold leading-tight tracking-normal sm:text-5xl">
              Realtime peace intelligence
            </h2>
            <p className="mt-5 max-w-lg leading-7 text-white/72">
              Sign in to review alerts, draft calm responses, and manage verified broadcasts without exposing reporter identities.
            </p>
          </div>

          <div className="grid gap-3 text-sm text-white/70 sm:grid-cols-3">
            <div className="border-t border-white/15 pt-3">Anonymous by default</div>
            <div className="border-t border-white/15 pt-3">Approved responders</div>
            <div className="border-t border-white/15 pt-3">Auditable actions</div>
          </div>
        </section>

        <section className="flex items-center justify-center px-5 py-8 sm:px-8">
          <form onSubmit={submitLogin} className="w-full max-w-md rounded border border-ink/10 bg-white p-5 shadow-panel sm:p-6">
            <div className="flex items-center gap-3">
              <div className="flex h-10 w-10 items-center justify-center rounded bg-lagoon/10 text-lagoon">
                <Shield size={20} />
              </div>
              <div>
                <h2 className="text-xl font-semibold">Dashboard login</h2>
                <p className="mt-1 text-sm text-ink/60">Authorized peace actor access</p>
              </div>
            </div>

            <label className="mt-6 block text-sm font-medium" htmlFor="email">
              Email
            </label>
            <input
              id="email"
              type="email"
              autoComplete="email"
              value={email}
              onChange={(event) => setEmail(event.target.value)}
              className="mt-2 min-h-11 w-full rounded border border-ink/15 bg-field px-3 text-sm outline-none focus:border-lagoon"
              required
            />

            <label className="mt-4 block text-sm font-medium" htmlFor="password">
              Password
            </label>
            <input
              id="password"
              type="password"
              autoComplete="current-password"
              value={password}
              onChange={(event) => setPassword(event.target.value)}
              className="mt-2 min-h-11 w-full rounded border border-ink/15 bg-field px-3 text-sm outline-none focus:border-lagoon"
              required
            />

            {error ? (
              <div className="mt-4 rounded border border-clay/30 bg-clay/10 px-3 py-2 text-sm text-clay" role="alert">
                {error}
              </div>
            ) : null}

            <button
              type="submit"
              className="mt-5 inline-flex min-h-11 w-full items-center justify-center gap-2 rounded bg-ink px-4 text-sm font-medium text-white hover:bg-ink/90"
              title="Sign in"
            >
              <ShieldCheck size={17} />
              <span>Sign in</span>
            </button>
          </form>
        </section>
      </div>
    </main>
  );
}

function NavItem({ icon: Icon, label, active = false, onSelect }) {
  return (
    <button
      type="button"
      onClick={onSelect}
      className={`flex min-h-10 items-center gap-3 rounded px-3 text-left transition ${
        active ? 'bg-ink text-white' : 'text-ink/70 hover:bg-ink/5 hover:text-ink'
      }`}
      title={label}
    >
      <Icon size={18} />
      <span>{label}</span>
    </button>
  );
}

function Metric({ stat }) {
  const Icon = stat.icon;
  return (
    <article className="rounded border border-ink/10 bg-white p-4 shadow-panel">
      <div className="flex items-center justify-between gap-3">
        <div>
          <p className="text-sm text-ink/60">{stat.label}</p>
          <p className="mt-2 text-3xl font-semibold">{stat.value}</p>
        </div>
        <Icon className={stat.tone} size={24} />
      </div>
      <p className="mt-3 text-sm text-ink/60">{stat.detail}</p>
    </article>
  );
}

function LiveWarningBoard({ casesData, selectedId, onSelect, apiState }) {
  const warnings = [...casesData].sort((a, b) => (b.riskScore ?? 0) - (a.riskScore ?? 0)).slice(0, 4);
  const highest = warnings[0] ?? cases[0];
  const criticalCount = casesData.filter((item) => item.riskLevel === 'critical').length;
  const highCount = casesData.filter((item) => item.riskLevel === 'high').length;

  return (
    <section className="rounded border border-ink bg-white shadow-panel">
      <div className="border-b border-ink px-4 py-4">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
          <div>
            <p className="text-xs font-semibold uppercase tracking-[0.18em] text-ink/55">Realtime warning room</p>
            <h3 className="mt-2 text-2xl font-semibold">Warnings needing mediator attention</h3>
          </div>
          <div className="grid grid-cols-2 gap-2 text-center">
            <div className="rounded border border-clay/30 bg-clay/10 px-3 py-2">
              <p className="text-2xl font-semibold text-clay">{criticalCount}</p>
              <p className="text-xs text-ink/60">Critical</p>
            </div>
            <div className="rounded border border-marigold/50 bg-marigold/15 px-3 py-2">
              <p className="text-2xl font-semibold">{highCount}</p>
              <p className="text-xs text-ink/60">High</p>
            </div>
          </div>
        </div>
        <div className="mt-4 grid gap-2 sm:grid-cols-[1fr_auto] sm:items-center">
          <p className="text-sm leading-6 text-ink/70">
            Top warning: <span className="font-medium text-ink">{highest.summary}</span>
          </p>
          <StatusPill label={apiState.detail} tone={apiState.status === 'live' ? 'bg-moss text-white' : 'bg-ink text-white'} />
        </div>
      </div>

      <div className="grid divide-y divide-line">
        {warnings.map((item) => (
          <button
            key={item.id}
            type="button"
            onClick={() => onSelect(item.id)}
            className={`grid gap-3 px-4 py-4 text-left transition md:grid-cols-[76px_1fr_auto] ${
              selectedId === item.id ? 'bg-ink text-white' : 'hover:bg-ink/[0.04]'
            }`}
          >
            <div>
              <p className="text-3xl font-semibold">{item.riskScore}</p>
              <p className={`text-xs ${selectedId === item.id ? 'text-white/70' : 'text-ink/55'}`}>Risk</p>
            </div>
            <div>
              <div className="flex flex-wrap items-center gap-2">
                <p className="font-medium">{item.publicCaseId}</p>
                <ChannelPill channel={item.channel} />
                <RiskPill level={item.riskLevel} />
              </div>
              <p className={`mt-1 text-sm leading-6 ${selectedId === item.id ? 'text-white/72' : 'text-ink/70'}`}>
                {item.summary}
              </p>
            </div>
            <p className={`text-sm ${selectedId === item.id ? 'text-white/70' : 'text-ink/60'} md:text-right`}>
              {item.region}
            </p>
          </button>
        ))}
      </div>
    </section>
  );
}

function DemoCaseSpotlight({ title, subtitle, casesData, selectedId, onSelect, emptyText }) {
  const visibleCases = casesData.slice(0, 4);

  return (
    <section className="rounded border border-ink/10 bg-white shadow-panel">
      <div className="flex flex-col gap-2 border-b border-ink/10 px-4 py-3 sm:flex-row sm:items-start sm:justify-between">
        <div>
          <h3 className="font-semibold">{title}</h3>
          <p className="mt-1 text-sm text-ink/60">{subtitle}</p>
        </div>
        <StatusPill label={`${casesData.length} cases`} tone="bg-ink text-white" />
      </div>
      <div className="grid divide-y divide-ink/10">
        {visibleCases.length === 0 ? (
          <p className="px-4 py-4 text-sm text-ink/60">{emptyText}</p>
        ) : (
          visibleCases.map((item) => (
            <button
              key={item.id}
              type="button"
              onClick={() => onSelect(item.id)}
              className={`grid gap-3 px-4 py-4 text-left transition sm:grid-cols-[72px_1fr] ${
                selectedId === item.id ? 'bg-ink text-white' : 'hover:bg-ink/[0.03]'
              }`}
            >
              <div>
                <p className="text-2xl font-semibold">{item.riskScore}</p>
                <p className={`text-xs ${selectedId === item.id ? 'text-white/70' : 'text-ink/55'}`}>Risk</p>
              </div>
              <div>
                <div className="flex flex-wrap items-center gap-2">
                  <p className="font-medium">{item.publicCaseId}</p>
                  <ChannelPill channel={item.channel} />
                  <RiskPill level={item.riskLevel} />
                  <CategoryPill category={item.conflictCategory} />
                </div>
                <p className={`mt-1 text-sm leading-6 ${selectedId === item.id ? 'text-white/72' : 'text-ink/70'}`}>
                  {item.summary}
                </p>
                <div className={`mt-3 rounded border px-3 py-2 ${
                  selectedId === item.id ? 'border-white/15 bg-white/10' : 'border-marigold/30 bg-marigold/10'
                }`}>
                  <p className={`text-xs font-semibold uppercase tracking-[0.14em] ${
                    selectedId === item.id ? 'text-white/65' : 'text-ink/55'
                  }`}>
                    AI explanation
                  </p>
                  <p className={`mt-1 text-sm leading-6 ${selectedId === item.id ? 'text-white/76' : 'text-ink/72'}`}>
                    {item.explanation}
                  </p>
                </div>
                <p className={`mt-2 text-xs ${selectedId === item.id ? 'text-white/60' : 'text-ink/55'}`}>
                  {item.region} - {item.status.replaceAll('_', ' ')}
                </p>
              </div>
            </button>
          ))
        )}
      </div>
    </section>
  );
}

function AIHistoricalPanel({ selectedCase }) {
  const caseScore = selectedCase.riskScore ?? 0;
  const historicalAverage = Math.round(trend.reduce((sum, item) => sum + item.baseline, 0) / trend.length);
  const currentHigh = trend[trend.length - 1]?.high ?? 0;
  const variance = currentHigh - historicalAverage;
  const action = caseScore >= 81 ? 'Immediate trusted review' : caseScore >= 61 ? 'Verify and prepare guidance' : 'Monitor and ask follow-up';

  return (
    <section className="rounded border border-ink/10 bg-white p-4 shadow-panel">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
        <div>
          <p className="text-xs font-semibold uppercase tracking-[0.18em] text-ink/55">AI + history</p>
          <h3 className="mt-2 text-xl font-semibold">Combined conflict signal analysis</h3>
        </div>
        <StatusPill label={action} tone={caseScore >= 81 ? 'bg-clay text-white' : caseScore >= 61 ? 'bg-marigold/30 text-ink' : 'bg-moss/10 text-moss'} />
      </div>

      <div className="mt-4 grid gap-3 sm:grid-cols-3">
        <div className="rounded border border-line bg-field p-3">
          <p className="text-sm text-ink/60">Selected risk</p>
          <p className="mt-2 text-3xl font-semibold">{caseScore}</p>
        </div>
        <div className="rounded border border-line bg-field p-3">
          <p className="text-sm text-ink/60">High now</p>
          <p className="mt-2 text-3xl font-semibold">{currentHigh}</p>
        </div>
        <div className="rounded border border-line bg-field p-3">
          <p className="text-sm text-ink/60">Vs baseline</p>
          <p className="mt-2 text-3xl font-semibold">{variance >= 0 ? '+' : ''}{variance}</p>
        </div>
      </div>

      <div className="mt-4 h-56">
        <ResponsiveContainer width="100%" height="100%">
          <LineChart data={trend}>
            <CartesianGrid strokeDasharray="3 3" stroke="rgba(0,0,0,0.12)" />
            <XAxis dataKey="hour" tickLine={false} axisLine={false} fontSize={12} />
            <YAxis tickLine={false} axisLine={false} fontSize={12} />
            <Tooltip cursor={{ stroke: 'rgba(0, 0, 0, 0.18)' }} />
            <Line type="monotone" dataKey="reports" stroke="#050505" strokeWidth={2} dot={false} />
            <Line type="monotone" dataKey="high" stroke="#c43e2f" strokeWidth={2} dot={{ r: 3 }} />
            <Line type="monotone" dataKey="baseline" stroke="#0057b8" strokeDasharray="4 4" strokeWidth={2} dot={false} />
          </LineChart>
        </ResponsiveContainer>
      </div>

      <div className="mt-4 rounded border border-line bg-field p-3">
        <p className="text-sm font-medium">AI explanation</p>
        <p className="mt-2 text-sm leading-6 text-ink/70">{selectedCase.explanation}</p>
      </div>
    </section>
  );
}

function CaseList({ casesData, selectedId, onSelect }) {
  const list = casesData.length > 0 ? casesData : cases;
  const groupedCases = groupCasesByConflictCategory(list);
  return (
    <section className="rounded border border-ink/10 bg-white shadow-panel">
      <div className="flex flex-col gap-2 border-b border-ink/10 px-4 py-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h3 className="font-semibold">Cases by major conflict category</h3>
          <p className="mt-1 text-sm text-ink/60">Each case is grouped by the strongest AI category signal.</p>
        </div>
        <StatusPill label={`${groupedCases.length} categories`} tone="bg-moss text-white" />
      </div>
      <div className="grid divide-y divide-ink/10">
        {groupedCases.map((group) => (
          <div key={group.id}>
            <div className="border-b border-ink/10 bg-field px-4 py-3">
              <div className="flex flex-col gap-2 sm:flex-row sm:items-start sm:justify-between">
                <div>
                  <h4 className="font-medium">{group.label}</h4>
                  <p className="mt-1 text-sm leading-5 text-ink/65">{group.description}</p>
                </div>
                <StatusPill label={`${group.cases.length} cases`} tone="bg-white text-ink ring-1 ring-ink/10" />
              </div>
            </div>
            <div className="grid divide-y divide-ink/10">
              {group.cases.map((item) => (
                <button
                  key={item.id}
                  type="button"
                  onClick={() => onSelect(item.id)}
                  className={`grid gap-2 px-4 py-4 text-left transition md:grid-cols-[1fr_auto] ${
                    selectedId === item.id ? 'bg-lagoon/10' : 'hover:bg-ink/[0.03]'
                  }`}
                >
                  <div>
                    <div className="flex flex-wrap items-center gap-2">
                      <p className="font-medium">{item.publicCaseId}</p>
                      <RiskPill level={item.riskLevel} />
                      <ChannelPill channel={item.channel} />
                      <CategoryPill category={item.conflictCategory} />
                    </div>
                    <p className="mt-1 text-sm text-ink/70">{item.summary}</p>
                    <div className="mt-3 h-2 overflow-hidden rounded bg-ink/10">
                      <div className="h-full rounded bg-ink" style={{ width: `${item.progress ?? 0}%` }} />
                    </div>
                  </div>
                  <div className="text-sm text-ink/60 md:text-right">
                    <p>{item.location}</p>
                    <p>{item.status.replaceAll('_', ' ')}</p>
                    <p>{item.reporter}</p>
                  </div>
                </button>
              ))}
            </div>
          </div>
        ))}
      </div>
    </section>
  );
}

function MessageCenter({ selectedCase, serverMessages, sentMessages, onSend, onCreateIncoming }) {
  const [draft, setDraft] = useState(
    'Thank you for sharing. Please avoid spreading unverified claims while trusted focal points check the report.'
  );
  const [incomingText, setIncomingText] = useState('');
  const [incomingChannel, setIncomingChannel] = useState('sms');
  const [status, setStatus] = useState('');

  const inbound = selectedCase.originalText
    ? [
        {
          id: `${selectedCase.id}_inbound`,
          direction: 'inbound',
          channel: selectedCase.channel,
          text: selectedCase.originalText,
          status: 'received',
          time: selectedCase.timeline?.[0]?.time || ''
        }
      ]
    : fallbackMessages[selectedCase.id] ?? [];
  const outbound = sentMessages.filter((message) => message.conversationId === (selectedCase.conversationId || selectedCase.id));
  const persistedIds = new Set(serverMessages.map((message) => message.id));
  const localOnly = outbound.filter((message) => !persistedIds.has(message.id));
  const thread = [...inbound, ...serverMessages, ...localOnly];

  async function submitResponse(event) {
    event.preventDefault();
    const didSend = await onSend(draft);
    if (didSend) {
      setStatus('Response queued for same-channel delivery.');
    }
  }

  async function submitIncoming(event) {
    event.preventDefault();
    setStatus('');
    try {
      await onCreateIncoming({
        channel: incomingChannel,
        text: incomingText,
        location_hint: 'South Sudan',
        language_hint: incomingChannel === 'sms' ? 'en' : ''
      });
      setIncomingText('');
      setStatus('Incoming message created and classified.');
    } catch {
      setStatus('Could not create incoming message. Check that the backend is running on port 8085.');
    }
  }

  return (
    <section className="grid gap-5">
      <article className="rounded border border-ink/10 bg-white shadow-panel">
        <div className="flex flex-col gap-2 border-b border-ink/10 px-4 py-3 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <h3 className="font-semibold">Messages</h3>
            <p className="mt-1 text-sm text-ink/60">{selectedCase.publicCaseId} - {selectedCase.channel}</p>
          </div>
          <StatusPill label={selectedCase.reporter} tone="bg-ink/5 text-ink" />
        </div>
        <div className="grid gap-3 p-4">
          {thread.map((message) => (
            <div
              key={message.id}
              className={`max-w-[86%] rounded border px-3 py-3 text-sm shadow-panel ${
                message.direction === 'outbound'
                  ? 'ml-auto border-lagoon/20 bg-lagoon/10'
                  : 'border-ink/10 bg-field'
              }`}
            >
              <div className="flex flex-wrap items-center gap-2 text-xs text-ink/60">
                <ChannelPill channel={message.channel} />
                <span>{message.direction}</span>
                <span>{message.status}</span>
                <span>{message.time}</span>
              </div>
              <p className="mt-2 leading-6 text-ink/80">{message.text}</p>
            </div>
          ))}
        </div>
      </article>

      <article className="rounded border border-ink/10 bg-white p-4 shadow-panel">
        <h3 className="font-semibold">Send response</h3>
        <form onSubmit={submitResponse} className="mt-3 grid gap-3">
          <textarea
            value={draft}
            onChange={(event) => setDraft(event.target.value)}
            rows={4}
            className="w-full resize-none rounded border border-ink/15 bg-field px-3 py-3 text-sm leading-6 outline-none focus:border-lagoon"
            aria-label="Response message"
          />
          <button
            type="submit"
            className="inline-flex min-h-10 items-center justify-center gap-2 rounded bg-ink px-4 text-sm font-medium text-white hover:bg-ink/90"
            title="Send response"
          >
            <Send size={17} />
            <span>Send message</span>
          </button>
        </form>
      </article>

      <article className="rounded border border-ink/10 bg-white p-4 shadow-panel">
        <h3 className="font-semibold">Create incoming test message</h3>
        <form onSubmit={submitIncoming} className="mt-3 grid gap-3">
          <select
            value={incomingChannel}
            onChange={(event) => setIncomingChannel(event.target.value)}
            className="min-h-10 rounded border border-ink/15 bg-field px-3 text-sm outline-none focus:border-lagoon"
            aria-label="Incoming channel"
          >
            <option value="sms">SMS</option>
            <option value="whatsapp">WhatsApp</option>
            <option value="telegram">Telegram</option>
            <option value="voice">Voice</option>
            <option value="web">Web</option>
          </select>
          <textarea
            value={incomingText}
            onChange={(event) => setIncomingText(event.target.value)}
            rows={3}
            className="w-full resize-none rounded border border-ink/15 bg-field px-3 py-3 text-sm leading-6 outline-none focus:border-lagoon"
            placeholder="Type an anonymous incoming report"
            aria-label="Incoming message"
            required
          />
          <button
            type="submit"
            className="inline-flex min-h-10 items-center justify-center gap-2 rounded border border-ink/15 px-4 text-sm font-medium hover:bg-ink/5"
            title="Create incoming message"
          >
            <MessageSquareReply size={17} />
            <span>Create incoming message</span>
          </button>
        </form>
        {status ? <p className="mt-3 text-sm text-ink/70">{status}</p> : null}
      </article>
    </section>
  );
}

function CaseDetail({ selectedCase, response, setResponse, responseStatus, onQueue, onUpdateWorkflow }) {
  return (
    <section className="grid gap-5 xl:grid-cols-[1fr_0.85fr]">
      <article className="rounded border border-ink/10 bg-white p-4 shadow-panel">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div>
            <h3 className="text-lg font-semibold">{selectedCase.publicCaseId}</h3>
            <p className="mt-1 text-sm text-ink/60">{selectedCase.region} - {selectedCase.location}</p>
          </div>
          <div className="text-right">
            <p className="text-3xl font-semibold">{selectedCase.riskScore}</p>
            <RiskPill level={selectedCase.riskLevel} />
          </div>
        </div>

        <div className="mt-4 rounded border border-marigold/40 bg-marigold/10 p-3">
          <div className="flex items-center gap-2 font-medium text-ink">
            <AlertTriangle size={18} className="text-clay" />
            <span>Risk explanation</span>
          </div>
          <p className="mt-2 text-sm leading-6 text-ink/75">{selectedCase.explanation}</p>
        </div>

        <div className="mt-4 flex flex-wrap gap-2">
          {selectedCase.categories.map((category) => (
            <StatusPill key={category} label={category.replaceAll('_', ' ')} tone="bg-ink/5 text-ink" />
          ))}
        </div>

        <ol className="mt-5 grid gap-4">
          {selectedCase.timeline.map((event) => (
            <li key={`${event.time}-${event.label}`} className="grid grid-cols-[64px_1fr] gap-3">
              <time className="text-sm font-medium text-ink/60">{event.time}</time>
              <div className="border-l-2 border-lagoon/50 pl-4">
                <p className="font-medium">{event.label}</p>
                <p className="mt-1 text-sm leading-6 text-ink/70">{event.detail}</p>
              </div>
            </li>
          ))}
        </ol>
      </article>

      <div className="grid gap-5">
        <CaseWorkflowPanel selectedCase={selectedCase} onUpdateWorkflow={onUpdateWorkflow} />
        <article className="rounded border border-ink/10 bg-white p-4 shadow-panel">
          <div className="flex items-center justify-between gap-3">
            <h3 className="font-semibold">Mediator response</h3>
            <StatusPill label={responseStatus} tone={responseStatus === 'queued' ? 'bg-moss text-white' : 'bg-ink/5 text-ink'} />
          </div>
          <textarea
            value={response}
            onChange={(event) => {
              setResponse(event.target.value);
            }}
            rows={7}
            className="mt-4 w-full resize-none rounded border border-ink/15 bg-field px-3 py-3 text-sm leading-6 outline-none focus:border-lagoon"
            aria-label="Mediator response"
          />
          <button
            type="button"
            onClick={onQueue}
            className="mt-3 inline-flex min-h-10 w-full items-center justify-center gap-2 rounded bg-ink px-4 text-sm font-medium text-white hover:bg-ink/90"
            title="Queue response"
          >
            <Send size={17} />
            <span>Queue response</span>
          </button>
        </article>
      </div>
    </section>
  );
}

function CaseWorkflowPanel({ selectedCase, onUpdateWorkflow }) {
  const [status, setStatus] = useState(selectedCase.status || 'confirmed');
  const [assignedTeam, setAssignedTeam] = useState(selectedCase.assignedTeam || 'Jonglei peace focal team');
  const [progress, setProgress] = useState(selectedCase.progress ?? 0);
  const [resolutionNote, setResolutionNote] = useState(selectedCase.resolutionNote || '');
  const [message, setMessage] = useState('');

  useEffect(() => {
    setStatus(selectedCase.status || 'confirmed');
    setAssignedTeam(selectedCase.assignedTeam || 'Jonglei peace focal team');
    setProgress(selectedCase.progress ?? 0);
    setResolutionNote(selectedCase.resolutionNote || '');
    setMessage('');
  }, [selectedCase.id, selectedCase.status, selectedCase.assignedTeam, selectedCase.progress, selectedCase.resolutionNote]);

  async function saveWorkflow(nextStatus = status, nextProgress = progress) {
    setMessage('');
    try {
      await onUpdateWorkflow(selectedCase.conversationId || selectedCase.id, {
        status: nextStatus,
        assigned_team: assignedTeam,
        progress: Number(nextProgress),
        resolution_note: resolutionNote
      });
      setMessage('Case workflow updated.');
    } catch {
      setMessage('Could not update case workflow.');
    }
  }

  return (
    <article className="rounded border border-ink/10 bg-white p-4 shadow-panel">
      <div className="flex items-center justify-between gap-3">
        <div>
          <h3 className="font-semibold">Case workflow</h3>
          <p className="mt-1 text-sm text-ink/60">Assign team, track progress, and close when resolved.</p>
        </div>
        <StatusPill label={status.replaceAll('_', ' ')} tone={status === 'resolved' ? 'bg-moss text-white' : 'bg-marigold/20 text-ink'} />
      </div>

      <div className="mt-4 grid gap-3">
        <select
          value={status}
          onChange={(event) => setStatus(event.target.value)}
          className="min-h-10 rounded border border-ink/15 bg-field px-3 text-sm outline-none focus:border-lagoon"
          aria-label="Case status"
        >
          <option value="confirmed">Confirmed risk</option>
          <option value="in_progress">In progress</option>
          <option value="blocked">Blocked</option>
          <option value="monitoring">Monitoring</option>
          <option value="resolved">Resolved</option>
        </select>
        <input
          value={assignedTeam}
          onChange={(event) => setAssignedTeam(event.target.value)}
          className="min-h-10 rounded border border-ink/15 bg-field px-3 text-sm outline-none focus:border-lagoon"
          placeholder="Assigned team"
          aria-label="Assigned team"
        />
        <label className="text-sm font-medium" htmlFor="case-progress">
          Progress: {progress}%
        </label>
        <input
          id="case-progress"
          type="range"
          min="0"
          max="100"
          step="5"
          value={progress}
          onChange={(event) => setProgress(Number(event.target.value))}
        />
        <textarea
          value={resolutionNote}
          onChange={(event) => setResolutionNote(event.target.value)}
          rows={3}
          className="w-full resize-none rounded border border-ink/15 bg-field px-3 py-3 text-sm leading-6 outline-none focus:border-lagoon"
          placeholder="Progress or resolution note"
          aria-label="Resolution note"
        />
        <div className="grid gap-2 sm:grid-cols-2">
          <button
            type="button"
            onClick={() => saveWorkflow()}
            className="inline-flex min-h-10 items-center justify-center gap-2 rounded border border-ink/15 px-4 text-sm font-medium hover:bg-ink/5"
            title="Save workflow"
          >
            <BadgeCheck size={17} />
            <span>Save progress</span>
          </button>
          <button
            type="button"
            onClick={() => {
              setStatus('resolved');
              setProgress(100);
              saveWorkflow('resolved', 100);
            }}
            className="inline-flex min-h-10 items-center justify-center gap-2 rounded bg-ink px-4 text-sm font-medium text-white hover:bg-ink/90"
            title="Mark resolved"
          >
            <CheckCircle2 size={17} />
            <span>Mark resolved</span>
          </button>
        </div>
      </div>
      {message ? <p className="mt-3 text-sm text-ink/70">{message}</p> : null}
    </article>
  );
}

function CaseBoard({ casesData, selectedId, onSelect, onUpdateWorkflow }) {
  const columns = [
    { id: 'confirmed', label: 'Confirmed risk' },
    { id: 'in_progress', label: 'In progress' },
    { id: 'blocked', label: 'Blocked' },
    { id: 'monitoring', label: 'Monitoring' },
    { id: 'resolved', label: 'Resolved' }
  ];

  async function moveCase(item, status) {
    const progressByStatus = {
      confirmed: Math.max(item.progress ?? 0, 10),
      in_progress: Math.max(item.progress ?? 0, 45),
      blocked: item.progress ?? 25,
      monitoring: Math.max(item.progress ?? 0, 70),
      resolved: 100
    };
    await onUpdateWorkflow(item.conversationId || item.id, {
      status,
      assigned_team: item.assignedTeam || 'Unassigned team',
      progress: progressByStatus[status],
      resolution_note: item.resolutionNote || ''
    });
  }

  return (
    <section className="rounded border border-ink/10 bg-white p-4 shadow-panel">
      <div className="flex flex-col gap-3 border-b border-ink/10 pb-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h3 className="text-lg font-semibold">Case board</h3>
          <p className="mt-1 text-sm text-ink/60">Track confirmed risk cases through team assignment, progress, and resolution.</p>
        </div>
        <StatusPill label="Task workflow" tone="bg-ink text-white" />
      </div>
      <div className="mt-4 grid gap-4 xl:grid-cols-5">
        {columns.map((column) => {
          const items = casesData.filter((item) => (item.status || 'confirmed') === column.id);
          return (
            <div key={column.id} className="rounded border border-line bg-field">
              <div className="flex items-center justify-between border-b border-line px-3 py-3">
                <p className="font-medium">{column.label}</p>
                <span className="rounded bg-white px-2 py-1 text-xs font-medium">{items.length}</span>
              </div>
              <div className="grid gap-3 p-3">
                {items.length === 0 ? (
                  <p className="text-sm text-ink/50">No cases</p>
                ) : (
                  items.map((item) => (
                    <article
                      key={item.id}
                      className={`rounded border bg-white p-3 shadow-panel ${selectedId === item.id ? 'border-ink' : 'border-line'}`}
                    >
                      <button type="button" onClick={() => onSelect(item.id)} className="w-full text-left">
                        <div className="flex items-center justify-between gap-2">
                          <p className="font-medium">{item.publicCaseId}</p>
                          <RiskPill level={item.riskLevel} />
                        </div>
                        <div className="mt-2">
                          <CategoryPill category={item.conflictCategory} />
                        </div>
                        <p className="mt-2 text-sm leading-5 text-ink/70">{item.summary}</p>
                        <p className="mt-2 text-xs text-ink/55">{item.assignedTeam || 'Unassigned'}</p>
                        <div className="mt-3 h-2 overflow-hidden rounded bg-ink/10">
                          <div className="h-full rounded bg-ink" style={{ width: `${item.progress ?? 0}%` }} />
                        </div>
                        <p className="mt-1 text-xs text-ink/55">{item.progress ?? 0}% complete</p>
                      </button>
                      <select
                        value={item.status || 'confirmed'}
                        onChange={(event) => moveCase(item, event.target.value)}
                        className="mt-3 min-h-9 w-full rounded border border-ink/15 bg-field px-2 text-xs outline-none focus:border-lagoon"
                        aria-label="Move case status"
                      >
                        {columns.map((option) => (
                          <option key={option.id} value={option.id}>{option.label}</option>
                        ))}
                      </select>
                    </article>
                  ))
                )}
              </div>
            </div>
          );
        })}
      </div>
    </section>
  );
}

function CodexUsagePanel() {
  const metrics = [
    { label: 'Codex workflows', value: '4', detail: 'Plan, build, review, verify' },
    { label: 'MVP surfaces', value: '8+', detail: 'API, channels, AI, dashboard, broadcasts, tests, docs, demo' },
    { label: 'Channel paths', value: '5', detail: 'SMS, voice, WhatsApp, Telegram, web' },
    { label: 'Evidence artifacts', value: '11', detail: 'Code, tests, docs, prompts, skills' }
  ];

  return (
    <section className="grid gap-5">
      <article className="rounded border border-ink bg-white p-5 shadow-panel">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
          <div>
            <p className="text-xs font-semibold uppercase tracking-[0.18em] text-ink/55">Codex usage</p>
            <h3 className="mt-2 text-2xl font-semibold">Codex-built hackathon evidence</h3>
            <p className="mt-3 max-w-3xl text-sm leading-6 text-ink/70">
              This page makes the Codex work visible for judging: repo instructions, structured prompts, autonomous edits,
              terminal verification, tests, security guardrails, demo docs, and the working omnichannel MVP.
            </p>
          </div>
          <div className="flex h-12 w-12 items-center justify-center rounded bg-ink text-white">
            <Bot size={24} />
          </div>
        </div>

        <div className="mt-5 grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
          {metrics.map((metric) => (
            <div key={metric.label} className="rounded border border-line bg-field p-3">
              <p className="text-sm text-ink/60">{metric.label}</p>
              <p className="mt-2 text-3xl font-semibold">{metric.value}</p>
              <p className="mt-2 text-sm leading-5 text-ink/65">{metric.detail}</p>
            </div>
          ))}
        </div>
      </article>

      <article className="rounded border border-ink/10 bg-white shadow-panel">
        <div className="border-b border-ink/10 px-4 py-3">
          <h3 className="font-semibold">Codex workflow used end to end</h3>
          <p className="mt-1 text-sm text-ink/60">The implementation was driven through explicit Codex-style phases.</p>
        </div>
        <div className="grid gap-3 p-4 lg:grid-cols-4">
          {codexWorkflow.map((step) => (
            <div key={step.phase} className="rounded border border-line bg-field p-4">
              <p className="text-sm font-semibold text-lagoon">{step.phase}</p>
              <p className="mt-2 font-medium">{step.artifact}</p>
              <p className="mt-2 text-sm leading-6 text-ink/70">{step.result}</p>
            </div>
          ))}
        </div>
      </article>

      <article className="rounded border border-ink/10 bg-white shadow-panel">
        <div className="border-b border-ink/10 px-4 py-3">
          <h3 className="font-semibold">What Codex produced</h3>
          <p className="mt-1 text-sm text-ink/60">Concrete implementation outcomes that map to the MVP and judging criteria.</p>
        </div>
        <div className="grid divide-y divide-line">
          {codexHighlights.map((item) => (
            <div key={item.title} className="grid gap-3 px-4 py-4 md:grid-cols-[1fr_auto] md:items-center">
              <div>
                <p className="font-medium">{item.title}</p>
                <p className="mt-1 text-sm leading-6 text-ink/70">{item.detail}</p>
              </div>
              <StatusPill
                label={item.status}
                tone={item.status === 'verified' ? 'bg-moss text-white' : item.status === 'ready' ? 'bg-lagoon/10 text-lagoon' : 'bg-ink text-white'}
              />
            </div>
          ))}
        </div>
      </article>

      <article className="rounded border border-ink/10 bg-white shadow-panel">
        <div className="border-b border-ink/10 px-4 py-3">
          <h3 className="font-semibold">Codex features demonstrated</h3>
          <p className="mt-1 text-sm text-ink/60">Capabilities from the bootcamp shown directly in this build.</p>
        </div>
        <div className="grid gap-2 p-4 sm:grid-cols-2 xl:grid-cols-3">
          {codexFeatureList.map((feature) => (
            <div key={feature} className="flex min-h-10 items-center gap-2 rounded border border-line bg-field px-3 text-sm">
              <CheckCircle2 size={16} className="text-moss" />
              <span>{feature}</span>
            </div>
          ))}
        </div>
      </article>

      <article className="rounded border border-ink/10 bg-white shadow-panel">
        <div className="border-b border-ink/10 px-4 py-3">
          <h3 className="font-semibold">Artifacts judges can inspect</h3>
          <p className="mt-1 text-sm text-ink/60">Files and folders that show Codex-generated implementation, docs, prompts, and skills.</p>
        </div>
        <div className="grid gap-2 p-4 sm:grid-cols-2 xl:grid-cols-3">
          {codexArtifacts.map((artifact) => (
            <div key={artifact} className="rounded border border-line bg-field px-3 py-2 font-mono text-xs text-ink/75">
              {artifact}
            </div>
          ))}
        </div>
      </article>

      <article className="rounded border border-ink/10 bg-white p-4 shadow-panel">
        <h3 className="font-semibold">Codex workflow evidence</h3>
        <div className="mt-4 grid gap-3 md:grid-cols-3">
          <InfoRow icon={BadgeCheck} label="Tests" value="Go tests cover channel normalization, AI parsing, report creation, broadcast guards, routing, and webhook behavior." />
          <InfoRow icon={LayoutDashboard} label="Dashboard" value="Frontend changes are verified with production builds and wired to live backend endpoints." />
          <InfoRow icon={ShieldCheck} label="Safety" value="Codex enforced privacy, consent, approval, no-secret handling, and calm non-inflammatory response rules." />
        </div>
      </article>
    </section>
  );
}

function PeaceActionPlan({ selectedCase }) {
  const score = selectedCase.riskScore ?? 0;
  const steps = [
    {
      label: 'Verify',
      detail: 'Check the report with trusted local focal points before sharing wider.',
      progress: Math.min(100, Math.max(40, score)),
      tone: 'bg-lagoon'
    },
    {
      label: 'De-escalate',
      detail: 'Use calm language that discourages rumors, blame, and retaliation.',
      progress: selectedCase.riskLevel === 'critical' ? 95 : 78,
      tone: 'bg-moss'
    },
    {
      label: 'Coordinate',
      detail: 'Assign a mediator, NGO contact, or community leader for follow-up.',
      progress: selectedCase.status === 'open' ? 62 : 82,
      tone: 'bg-marigold'
    },
    {
      label: 'Broadcast',
      detail: 'Send verified safety guidance only after approval and consent checks.',
      progress: score >= 61 ? 72 : 46,
      tone: 'bg-plum'
    }
  ];

  return (
    <section className="rounded border border-ink/10 bg-white p-4 shadow-panel">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
        <div>
          <h3 className="font-semibold">Peace resolution action points</h3>
          <p className="mt-1 text-sm text-ink/60">{selectedCase.publicCaseId} response path</p>
        </div>
        <div className="text-left sm:text-right">
          <p className="text-3xl font-semibold">{score}</p>
          <RiskPill level={selectedCase.riskLevel} />
        </div>
      </div>

      <div className="mt-4 grid gap-3">
        {steps.map((step, index) => (
          <div key={step.label} className="rounded border border-ink/10 bg-field p-3">
            <div className="flex items-center justify-between gap-3">
              <div className="flex items-center gap-3">
                <span className="flex h-8 w-8 items-center justify-center rounded bg-white text-sm font-semibold text-ink shadow-panel">
                  {index + 1}
                </span>
                <div>
                  <p className="font-medium">{step.label}</p>
                  <p className="mt-1 text-sm leading-5 text-ink/65">{step.detail}</p>
                </div>
              </div>
              <span className="text-sm font-medium text-ink/60">{step.progress}%</span>
            </div>
            <div className="mt-3 h-2 overflow-hidden rounded bg-white">
              <div className={`h-full rounded ${step.tone}`} style={{ width: `${step.progress}%` }} />
            </div>
          </div>
        ))}
      </div>
    </section>
  );
}

function MemberRegistry({ members, onRegister }) {
  const [form, setForm] = useState({
    name: '',
    role: 'community_member',
    channel: 'sms',
    address: '',
    language: 'en',
    region: 'Jonglei',
    consent: true
  });
  const [status, setStatus] = useState('');

  async function submitMember(event) {
    event.preventDefault();
    setStatus('');
    try {
      await onRegister(form);
      setForm((current) => ({ ...current, name: '', address: '' }));
      setStatus('Member registered for consent-based broadcasts.');
    } catch {
      setStatus('Could not register member. Check the backend and required fields.');
    }
  }

  const consented = members.filter((member) => member.consent).length;

  return (
    <section className="grid gap-5 xl:grid-cols-[0.9fr_1.1fr]">
      <article className="rounded border border-ink/10 bg-white p-4 shadow-panel">
        <div className="flex items-center justify-between gap-3">
          <div>
            <h3 className="font-semibold">Register broadcast member</h3>
            <p className="mt-1 text-sm text-ink/60">Consent is required before safety broadcasts are sent.</p>
          </div>
          <UsersRound size={21} className="text-lagoon" />
        </div>

        <form onSubmit={submitMember} className="mt-4 grid gap-3">
          <input
            value={form.name}
            onChange={(event) => setForm((current) => ({ ...current, name: event.target.value }))}
            className="min-h-10 rounded border border-ink/15 bg-field px-3 text-sm outline-none focus:border-lagoon"
            placeholder="Member or group name"
            aria-label="Member name"
          />
          <div className="grid gap-3 sm:grid-cols-2">
            <select
              value={form.role}
              onChange={(event) => setForm((current) => ({ ...current, role: event.target.value }))}
              className="min-h-10 rounded border border-ink/15 bg-field px-3 text-sm outline-none focus:border-lagoon"
              aria-label="Member role"
            >
              <option value="community_member">Community member</option>
              <option value="mediator">Mediator</option>
              <option value="youth_leader">Youth leader</option>
              <option value="women_peace_group">Women peace group</option>
              <option value="ngo_focal_point">NGO focal point</option>
            </select>
            <select
              value={form.channel}
              onChange={(event) => setForm((current) => ({ ...current, channel: event.target.value }))}
              className="min-h-10 rounded border border-ink/15 bg-field px-3 text-sm outline-none focus:border-lagoon"
              aria-label="Preferred channel"
            >
              <option value="sms">SMS</option>
              <option value="whatsapp">WhatsApp</option>
              <option value="telegram">Telegram</option>
              <option value="voice">Voice</option>
            </select>
          </div>
          <input
            value={form.address}
            onChange={(event) => setForm((current) => ({ ...current, address: event.target.value }))}
            className="min-h-10 rounded border border-ink/15 bg-field px-3 text-sm outline-none focus:border-lagoon"
            placeholder="Phone number or chat ID"
            aria-label="Reply address"
            required
          />
          <div className="grid gap-3 sm:grid-cols-2">
            <input
              value={form.region}
              onChange={(event) => setForm((current) => ({ ...current, region: event.target.value }))}
              className="min-h-10 rounded border border-ink/15 bg-field px-3 text-sm outline-none focus:border-lagoon"
              placeholder="Region"
              aria-label="Region"
              required
            />
            <input
              value={form.language}
              onChange={(event) => setForm((current) => ({ ...current, language: event.target.value }))}
              className="min-h-10 rounded border border-ink/15 bg-field px-3 text-sm outline-none focus:border-lagoon"
              placeholder="Language"
              aria-label="Language"
            />
          </div>
          <label className="flex items-center gap-2 text-sm text-ink/75">
            <input
              type="checkbox"
              checked={form.consent}
              onChange={(event) => setForm((current) => ({ ...current, consent: event.target.checked }))}
              className="h-4 w-4"
            />
            Consent confirmed for safety broadcasts
          </label>
          <button
            type="submit"
            className="inline-flex min-h-10 items-center justify-center gap-2 rounded bg-ink px-4 text-sm font-medium text-white hover:bg-ink/90"
            title="Register member"
          >
            <UsersRound size={17} />
            <span>Register member</span>
          </button>
        </form>
        {status ? <p className="mt-3 text-sm text-ink/70">{status}</p> : null}
      </article>

      <article className="rounded border border-ink/10 bg-white shadow-panel">
        <div className="flex flex-col gap-2 border-b border-ink/10 px-4 py-3 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <h3 className="font-semibold">Broadcast members</h3>
            <p className="mt-1 text-sm text-ink/60">{members.length} registered, {consented} consented</p>
          </div>
          <StatusPill label="PII masked" tone="bg-ink/5 text-ink" />
        </div>
        <div className="grid divide-y divide-ink/10">
          {members.length === 0 ? (
            <p className="p-4 text-sm text-ink/60">No registered members yet.</p>
          ) : (
            members.map((member) => (
              <div key={member.id} className="grid gap-2 px-4 py-3 text-sm md:grid-cols-[1fr_auto]">
                <div>
                  <div className="flex flex-wrap items-center gap-2">
                    <p className="font-medium">{member.name}</p>
                    <ChannelPill channel={member.channel} />
                    <StatusPill label={member.consent ? 'consented' : 'no consent'} tone={member.consent ? 'bg-moss/10 text-moss' : 'bg-clay/15 text-clay'} />
                  </div>
                  <p className="mt-1 text-ink/60">{member.role.replaceAll('_', ' ')} - {member.region} - {member.language}</p>
                </div>
                <p className="text-ink/60 md:text-right">#{member.recipient_hash.slice(0, 10)}</p>
              </div>
            ))
          )}
        </div>
      </article>
    </section>
  );
}

function MapPanel({ selectedCase }) {
  const points = [
    { label: 'Jonglei', x: '58%', y: '46%', tone: 'bg-clay' },
    { label: 'Upper Nile', x: '60%', y: '28%', tone: 'bg-marigold' },
    { label: 'Unity', x: '42%', y: '34%', tone: 'bg-plum' },
    { label: 'Central Equatoria', x: '50%', y: '76%', tone: 'bg-lagoon' },
    { label: 'Warrap', x: '35%', y: '48%', tone: 'bg-moss' },
    { label: 'Lakes', x: '44%', y: '59%', tone: 'bg-ink' }
  ];

  return (
    <section className="rounded border border-ink/10 bg-white p-4 shadow-panel">
      <div className="flex items-center justify-between gap-3">
        <h3 className="font-semibold">Incident map</h3>
        <MapPin size={19} className="text-lagoon" />
      </div>
      <div className="map-grid relative mt-4 h-72 overflow-hidden rounded border border-ink/10 bg-[#e8ece0]">
        <div className="absolute inset-x-6 top-12 h-12 -rotate-6 rounded-full bg-lagoon/15" />
        <div className="absolute bottom-8 left-8 right-10 h-16 rotate-3 rounded-full bg-moss/15" />
        {points.map((point) => (
          <div
            key={point.label}
            className="absolute flex -translate-x-1/2 -translate-y-1/2 items-center gap-2"
            style={{ left: point.x, top: point.y }}
          >
            <span className={`h-3 w-3 rounded-full ${point.tone} ring-4 ring-white`} />
            <span className="rounded bg-white px-2 py-1 text-xs shadow-panel">{point.label}</span>
          </div>
        ))}
      </div>
      <p className="mt-3 text-sm text-ink/70">Selected: {selectedCase.location}</p>
      <div className="mt-3 grid gap-2">
        {contextNotes.map((note) => (
          <div key={note.label} className="grid grid-cols-[92px_1fr] gap-2 text-sm">
            <span className="font-medium text-ink">{note.label}</span>
            <span className="text-ink/70">{note.value}</span>
          </div>
        ))}
      </div>
    </section>
  );
}

function TrendPanel() {
  return (
    <section className="rounded border border-ink/10 bg-white p-4 shadow-panel">
      <div className="flex items-center justify-between gap-3">
        <h3 className="font-semibold">Report trend</h3>
        <Globe2 size={19} className="text-moss" />
      </div>
      <div className="mt-4 h-56">
        <ResponsiveContainer width="100%" height="100%">
          <BarChart data={trend}>
            <CartesianGrid strokeDasharray="3 3" stroke="rgba(23,32,38,0.12)" />
            <XAxis dataKey="hour" tickLine={false} axisLine={false} fontSize={12} />
            <YAxis tickLine={false} axisLine={false} fontSize={12} />
            <Tooltip cursor={{ fill: 'rgba(31, 122, 140, 0.08)' }} />
            <Bar dataKey="reports" fill="#1f7a8c" radius={[4, 4, 0, 0]} />
            <Bar dataKey="high" fill="#b85c38" radius={[4, 4, 0, 0]} />
          </BarChart>
        </ResponsiveContainer>
      </div>
    </section>
  );
}

function BroadcastCenter({ broadcast, setBroadcast, deliveries, onApprove, onSend }) {
  const canSend = broadcast.status === 'approved';

  return (
    <section className="rounded border border-ink/10 bg-white shadow-panel">
      <div className="flex flex-col gap-3 border-b border-ink/10 px-4 py-4 lg:flex-row lg:items-center lg:justify-between">
        <div>
          <h3 className="text-lg font-semibold">Broadcast center</h3>
          <p className="mt-1 text-sm text-ink/60">{broadcast.purpose}</p>
        </div>
        <div className="flex flex-wrap gap-2">
          <StatusPill label={broadcast.status} tone={broadcast.status === 'approved' ? 'bg-moss text-white' : broadcast.status === 'sending' ? 'bg-lagoon text-white' : 'bg-marigold/20 text-ink'} />
          <button
            type="button"
            onClick={onApprove}
            disabled={broadcast.status !== 'draft'}
            className="inline-flex min-h-10 items-center gap-2 rounded border border-ink/15 px-3 text-sm font-medium disabled:cursor-not-allowed disabled:opacity-45"
            title="Approve broadcast"
          >
            <BadgeCheck size={17} />
            <span>Approve</span>
          </button>
          <button
            type="button"
            onClick={onSend}
            disabled={!canSend}
            className="inline-flex min-h-10 items-center gap-2 rounded bg-ink px-3 text-sm font-medium text-white disabled:cursor-not-allowed disabled:opacity-45"
            title="Send broadcast"
          >
            <RadioTower size={17} />
            <span>Send</span>
          </button>
        </div>
      </div>

      <div className="grid gap-5 p-4 xl:grid-cols-[0.95fr_1.05fr]">
        <div>
          <label className="text-sm font-medium" htmlFor="broadcast-body">
            Message body
          </label>
          <textarea
            id="broadcast-body"
            value={broadcast.body}
            onChange={(event) => setBroadcast((current) => ({ ...current, body: event.target.value }))}
            rows={5}
            className="mt-2 w-full resize-none rounded border border-ink/15 bg-field px-3 py-3 text-sm leading-6 outline-none focus:border-lagoon"
          />
          <div className="mt-3 grid gap-3 sm:grid-cols-2">
            <InfoRow icon={Smartphone} label="Channels" value={broadcast.channels.join(', ')} />
            <InfoRow icon={Volume2} label="Voice script" value={broadcast.voiceScript} />
          </div>
        </div>

        <div className="overflow-hidden rounded border border-ink/10">
          <div className="grid grid-cols-[1fr_120px_132px] bg-ink px-3 py-2 text-sm font-medium text-white">
            <span>Recipient group</span>
            <span>Channel</span>
            <span>Status</span>
          </div>
          <div className="divide-y divide-ink/10">
            {deliveries.map((delivery) => (
              <div key={delivery.id} className="grid grid-cols-[1fr_120px_132px] items-center px-3 py-3 text-sm">
                <span>{delivery.recipient}</span>
                <ChannelPill channel={delivery.channel} />
                <DeliveryPill status={delivery.status} />
              </div>
            ))}
          </div>
        </div>
      </div>
    </section>
  );
}

function InfoRow({ icon: Icon, label, value }) {
  return (
    <div className="rounded border border-ink/10 bg-field p-3">
      <div className="flex items-center gap-2 text-sm font-medium">
        <Icon size={17} className="text-lagoon" />
        <span>{label}</span>
      </div>
      <p className="mt-2 text-sm leading-6 text-ink/70">{value}</p>
    </div>
  );
}

function RiskPill({ level }) {
  const tones = {
    low: 'bg-moss/10 text-moss',
    medium: 'bg-marigold/20 text-ink',
    high: 'bg-clay/15 text-clay',
    critical: 'bg-clay text-white'
  };
  return <StatusPill label={level} tone={tones[level] ?? tones.medium} />;
}

function ChannelPill({ channel }) {
  return <StatusPill label={channel} tone="bg-lagoon/10 text-lagoon" />;
}

function CategoryPill({ category }) {
  return <StatusPill label={category?.label ?? 'Other community signals'} tone="bg-ink/5 text-ink" />;
}

function DeliveryPill({ status }) {
  const tones = {
    queued: 'bg-marigold/20 text-ink',
    sent: 'bg-lagoon/10 text-lagoon',
    delivered: 'bg-moss/10 text-moss',
    failed: 'bg-clay/15 text-clay',
    skipped_no_consent: 'bg-ink/5 text-ink/70',
    skipped_missing_address: 'bg-ink/5 text-ink/70'
  };
  const Icon = status === 'delivered' || status === 'sent' ? CheckCircle2 : UsersRound;
  return (
    <span className={`inline-flex min-h-7 items-center justify-center gap-1 rounded px-2 text-xs font-medium ${tones[status] ?? tones.queued}`}>
      <Icon size={13} />
      <span>{status.replaceAll('_', ' ')}</span>
    </span>
  );
}

function StatusPill({ label, tone }) {
  return (
    <span className={`inline-flex min-h-7 items-center justify-center rounded px-2 text-xs font-medium ${tone}`}>
      {label}
    </span>
  );
}

export default App;
