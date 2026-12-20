import {
  IMAGE_REFERER,
  InsApiError,
  NormalizedComment,
  NormalizedMedia,
  apiAuthStatus,
  apiImportCookie,
  apiLogout,
  clearMediaCache,
  extractMediasFromPayload,
  fetchMediaDetail,
  getCachedMedia,
  getCookie,
  hasSessionCookie,
  igRequestJSON,
  isDigits,
  isPostReference,
  kvGet,
  kvSet,
  parseProfileQuery,
  parseWorkID,
  putCachedMedia,
  toInt,
  trimStr,
} from "./api";

export interface CatalogCard {
  id: string;
  work_id?: string;
  title: string;
  content_kind?: string;
  genres?: string[];
  actors?: string[];
  poster_url?: string;
  remarks?: string;
  description?: string;
  heat_value?: number;
  playable?: boolean;
  poster_aspect?: number;
  avatar_url?: string;
  author_id?: string;
  author_token?: string;
}

export interface FeedSection {
  id: string;
  type?: string;
  title: string;
  subtitle?: string;
  cards: CatalogCard[];
}

export interface HomeFeed {
  sections: FeedSection[];
  next_cursor?: string;
  has_more?: boolean;
}

export interface BrowseQuery {
  query?: string;
  kind?: string;
  genre?: string;
  area?: string;
  year?: string;
  sort?: string;
  page?: number;
  limit?: number;
  filters?: Record<string, string>;
}

export interface BrowsePage {
  cards: CatalogCard[];
  page: number;
  has_more: boolean;
}

export interface Suggestion {
  label: string;
  subtitle?: string;
  variant_id?: string;
  playable?: boolean;
}

export interface GalleryImage {
  url: string;
  width?: number;
  height?: number;
}

export interface NoteUser {
  id: string;
  name: string;
  token?: string;
}

export interface NoteSocial {
  author_id?: string;
  author_name?: string;
  author_avatar?: string;
  author_token?: string;
  at_users?: NoteUser[];
  time_text?: string;
  location?: string;
  tags?: string[];
  likes?: number;
  collects?: number;
  comments?: number;
  shares?: number;
  liked?: boolean;
  collected?: boolean;
  following?: boolean;
}

export interface WorkDetail {
  card: CatalogCard;
  description?: string;
  current_episode_count?: number;
  total_episode_count?: number;
  episode_progress_text?: string;
  images?: GalleryImage[];
  variants?: Array<{ id: string; title: string; remarks?: string }>;
  social?: NoteSocial;
}

export interface EpisodeItem {
  id: string;
  number: number;
  track?: string;
  key?: string;
  title: string;
  token: string;
}

export interface EpisodePage {
  episodes: EpisodeItem[];
  offset: number;
  limit: number;
  total_count: number;
  has_more: boolean;
}

export interface LineOption {
  id: string;
  provider_id: string;
  label: string;
  url: string;
  url_kind: string;
  backup_urls?: string[];
  resolve_required?: boolean;
  preference_weight?: number;
  quality?: string;
}

export interface EpisodeResolve {
  episode_id: string;
  episode_token: string;
  display_name?: string;
  episode_number?: number;
  prev_episode_token?: string;
  next_episode_token?: string;
  lines: LineOption[];
}

export interface ResolvedStream {
  stream_url: string;
  url_kind: string;
  lines: LineOption[];
  provider_id?: string;
  label?: string;
  headers?: Record<string, string>;
}

export interface ShortDramaItem {
  card: CatalogCard;
  playback_entry: {
    episode_id: string;
    token: string;
    display_name?: string;
    episode_number?: number;
    provider_id?: string;
    play_from?: string;
    resolve_required?: boolean;
  };
}

export interface ShortDramaFeed {
  items: ShortDramaItem[];
  next_cursor?: string;
  has_more?: boolean;
}

export interface UserProfile {
  id: string;
  name: string;
  avatar?: string;
  red_id?: string;
  location?: string;
  desc?: string;
  follows?: number;
  fans?: number;
  liked?: number;
  following?: boolean;
}

export interface CommentItem {
  id: string;
  author: string;
  avatar?: string;
  text: string;
  time_text?: string;
  location?: string;
  like_count?: number;
  liked?: boolean;
  reply_count?: number;
  pinned?: boolean;
  is_author?: boolean;
  images?: string[];
  author_id?: string;
  author_token?: string;
  at_users?: NoteUser[];
  replies?: CommentReplyItem[];
  reply_cursor?: string;
  reply_has_more?: boolean;
}

export interface CommentReplyItem extends CommentItem {
  reply_to?: string;
}

export interface CommentsPage {
  comments: CommentItem[];
  cursor?: string;
  has_more?: boolean;
  root_id?: string;
  replies?: CommentReplyItem[];
  reply_cursor?: string;
  reply_has_more?: boolean;
}

export interface AuthInfo {
  signed_in: boolean;
  is_guest?: boolean;
  user_id?: string;
  nickname?: string;
}

const EXPLORE_CHANNEL = {
  id: "explore",
  title: "发现",
  kind: "grid",
  filters: [
    {
      key: "category",
      label: "频道",
      options: [
        { value: "recommend", label: "推荐" },
        { value: "following", label: "关注" },
        { value: "photography", label: "摄影" },
        { value: "travel", label: "旅行" },
        { value: "nature", label: "自然" },
        { value: "sports", label: "运动" },
        { value: "art", label: "艺术" },
        { value: "tech", label: "科技" },
      ],
    },
  ],
};

const VIDEO_CHANNEL = {
  id: "video",
  title: "Reels",
  kind: "short_feed",
};

const ME_CHANNEL = {
  id: "me",
  title: "我的",
  kind: "grid",
  filters: [
    {
      key: "tab",
      label: "栏目",
      options: [
        { value: "posts", label: "作品" },
        { value: "saved", label: "收藏" },
        { value: "liked", label: "赞过" },
      ],
    },
  ],
};

const CATEGORY_TAGS: Record<string, string> = {
  photography: "photography",
  travel: "travel",
  nature: "nature",
  sports: "sports",
  art: "art",
  tech: "technology",
};

const CURATED_ACCOUNTS: Record<string, string[]> = {
  recommend: ["instagram", "natgeo", "nasa", "9gag", "ted", "bbcnews"],
  photography: ["natgeo", "natgeotravel", "magnumphotos", "leica_camera", "sonyalpha"],
  travel: ["natgeotravel", "beautifuldestinations", "lonelyplanet", "earthpix", "wonderful_places"],
  nature: ["natgeowild", "nasa", "earth", "bbcearth", "discoverearth"],
  sports: ["nba", "espn", "f1", "nike", "redbull"],
  art: ["moma", "museelouvre", "art", "designboom", "archdigest"],
  tech: ["apple", "google", "spacex", "verge", "mkbhd"],
  reels: ["instagram", "9gag", "nba", "natgeo", "redbull", "nasa"],
};

function extractHashtags(text: string): string[] {
  if (!text) return [];
  const re = /#([A-Za-z0-9_\u00C0-\u024F\u4E00-\u9FFF\u3040-\u30FF\uAC00-\uD7AF]+)/g;
  const seen = new Set<string>();
  const out: string[] = [];
  let m: RegExpExecArray | null;
  while ((m = re.exec(text)) !== null) {
    const tag = m[1];
    const key = tag.toLowerCase();
    if (!seen.has(key)) {
      seen.add(key);
      out.push(tag);
    }
  }
  return out;
}

function extractMentions(text: string): NoteUser[] {
  if (!text) return [];
  const re = /(?:^|[^\w.])@([A-Za-z0-9._]{1,30})/g;
  const seen = new Set<string>();
  const out: NoteUser[] = [];
  let m: RegExpExecArray | null;
  while ((m = re.exec(text)) !== null) {
    const handle = m[1].replace(/\.+$/, "");
    if (!handle) continue;
    const key = handle.toLowerCase();
    if (!seen.has(key)) {
      seen.add(key);
      out.push({ id: handle, name: handle, token: handle });
    }
  }
  return out;
}

function fmtRelativeTime(sec: number): string {
  if (!sec || sec <= 0) return "";
  const ms = sec > 1e12 ? sec : sec * 1000;
  const d = new Date(ms);
  const diffDays = Math.floor((Date.now() - ms) / 86400000);
  if (diffDays <= 0) {
    const hh = String(d.getHours()).padStart(2, "0");
    const mi = String(d.getMinutes()).padStart(2, "0");
    return `${hh}:${mi}`;
  }
  if (diffDays < 7) return `${diffDays} 天前`;
  const yyyy = d.getFullYear();
  const mm = String(d.getMonth() + 1).padStart(2, "0");
  const dd = String(d.getDate()).padStart(2, "0");
  return `${yyyy}-${mm}-${dd}`;
}

function fmtDuration(sec: number): string {
  const total = Math.max(0, Math.round(sec));
  const mm = Math.floor(total / 60);
  const ss = total % 60;
  return `${mm}:${String(ss).padStart(2, "0")}`;
}

function mediaToCard(m: NormalizedMedia): CatalogCard {
  const w = m.cover?.width || 0;
  const h = m.cover?.height || 0;
  const aspect = w > 0 && h > 0 ? Math.round((w / h) * 1000) / 1000 : undefined;
  const authorName = m.user.fullName || m.user.username;
  const authorId = m.user.username || m.user.pk || undefined;
  const authorToken = m.user.pk || m.user.username || undefined;
  const remarks = m.hasVideo
    ? (m.slides.length > 1 ? "视频合集" : "视频")
    : (m.slides.length > 1 ? `${m.slides.length} 图` : "图文");

  return {
    id: m.canonicalId,
    title: m.title,
    content_kind: m.hasVideo ? "video" : "gallery",
    playable: m.hasVideo,
    poster_url: m.cover?.url || undefined,
    poster_aspect: aspect,
    avatar_url: m.user.avatarUrl || undefined,
    actors: authorName ? [authorName] : undefined,
    author_id: authorId,
    author_token: authorToken,
    heat_value: m.likeCount || undefined,
    description: m.caption || undefined,
    remarks,
  };
}

function cacheAndMapCards(medias: NormalizedMedia[]): CatalogCard[] {
  const cards: CatalogCard[] = [];
  for (const m of medias) {
    putCachedMedia(m, false);
    cards.push(mediaToCard(m));
  }
  return cards;
}

function filterCardsByMediaType(cards: CatalogCard[], mediaType: string): CatalogCard[] {
  if (mediaType === "video") {
    return cards.filter((c) => c.content_kind === "video" || c.playable === true);
  }
  if (mediaType === "image") {
    return cards.filter((c) => c.content_kind === "gallery");
  }
  return cards;
}

function filterMediasByMediaType(medias: NormalizedMedia[], mediaType: string): NormalizedMedia[] {
  if (mediaType === "video") return medias.filter((m) => m.hasVideo);
  if (mediaType === "image") return medias.filter((m) => !m.hasVideo);
  return medias;
}

function buildEpisodes(m: NormalizedMedia): EpisodeItem[] {
  const videoSlides = m.slides.filter((s) => s.isVideo);
  return videoSlides.map((slide, idx) => ({
    id: `${m.canonicalId}:${slide.index}`,
    number: idx + 1,
    title: videoSlides.length > 1 ? `视频 ${idx + 1}` : (m.title || "播放"),
    token: `${m.canonicalId}:${slide.index}`,
  }));
}

function buildLineOptions(m: NormalizedMedia, slideIndex: number): LineOption[] {
  const slide = m.slides.find((s) => s.index === slideIndex && s.isVideo)
    || m.slides.find((s) => s.isVideo);
  if (!slide || !slide.videos.length) return [];

  const byQuality = new Map<string, LineOption>();
  const lines: LineOption[] = [];
  for (const v of slide.videos) {
    const existing = byQuality.get(v.quality);
    if (existing) {
      if (!existing.backup_urls) existing.backup_urls = [];
      if (existing.url !== v.url && !existing.backup_urls.includes(v.url)) {
        existing.backup_urls.push(v.url);
      }
      continue;
    }
    const line: LineOption = {
      id: `ig_${v.quality}`,
      provider_id: "ig_cdn",
      label: v.label,
      url: v.url,
      url_kind: "mp4",
      quality: v.quality,
      preference_weight: 100 - lines.length,
    };
    byQuality.set(v.quality, line);
    lines.push(line);
  }
  return lines;
}

function mapNormalizedComment(c: NormalizedComment, includeReplies = true): CommentItem {
  const atUsers = extractMentions(c.text);
  const item: CommentItem = {
    id: c.id,
    author: c.authorName || c.authorUsername || "Instagram 用户",
    avatar: c.authorAvatar || undefined,
    text: c.text,
    time_text: fmtRelativeTime(c.createdAtSec) || undefined,
    like_count: c.likeCount || undefined,
    liked: c.liked || undefined,
    reply_count: c.replyCount || undefined,
    author_id: c.authorUsername || c.authorPk || undefined,
    author_token: c.authorPk || c.authorUsername || undefined,
    at_users: atUsers.length ? atUsers : undefined,
  };
  if (includeReplies && c.previewReplies.length > 0) {
    item.replies = c.previewReplies.map((r) => ({
      ...mapNormalizedComment(r, false),
    }));
    item.reply_has_more = c.replyCount > c.previewReplies.length || undefined;
  }
  return item;
}

function mapRawRestComment(raw: any): CommentItem | null {
  if (!raw || typeof raw !== "object") return null;
  const id = trimStr(String(raw.pk ?? raw.id ?? ""));
  const text = trimStr(raw.text);
  if (!id && !text) return null;
  const u = raw.user || raw.from || raw.owner || {};
  const username = trimStr(u.username);
  const authorName = trimStr(u.full_name) || username || "Instagram 用户";
  const authorPk = trimStr(String(u.pk ?? u.id ?? ""));
  const avatar = trimStr(u.profile_pic_url || u.profile_picture);
  const atUsers = extractMentions(text);

  const item: CommentItem = {
    id: id || "c_" + Date.now(),
    author: authorName,
    avatar: avatar || undefined,
    text,
    time_text: fmtRelativeTime(toInt(raw.created_at_utc ?? raw.created_at ?? raw.created_time)) || undefined,
    like_count: toInt(raw.comment_like_count ?? raw.like_count) || undefined,
    liked: raw.has_liked_comment === true || undefined,
    reply_count: toInt(raw.child_comment_count) || undefined,
    author_id: username || authorPk || undefined,
    author_token: authorPk || username || undefined,
    at_users: atUsers.length ? atUsers : undefined,
  };

  if (Array.isArray(raw.preview_child_comments) && raw.preview_child_comments.length > 0) {
    const replies: CommentReplyItem[] = [];
    for (const child of raw.preview_child_comments) {
      const mapped = mapRawRestComment(child);
      if (mapped) replies.push({ ...mapped });
    }
    if (replies.length) {
      item.replies = replies;
      item.reply_cursor = trimStr(raw.next_max_child_cursor || raw.next_min_child_cursor) || undefined;
      item.reply_has_more =
        raw.has_more_tail_child_comments === true ||
        raw.has_more_head_child_comments === true ||
        (toInt(raw.child_comment_count) > replies.length) ||
        undefined;
    }
  }
  return item;
}

async function fetchPublicAccountMedias(username: string): Promise<{ medias: NormalizedMedia[]; nextCursor: string; hasMore: boolean }> {
  const data = await igRequestJSON("/api/v1/users/web_profile_info/", {
    query: { username },
  });
  const medias = extractMediasFromPayload(data);
  const pageInfo = data?.data?.user?.edge_owner_to_timeline_media?.page_info || {};
  const nextCursor = trimStr(pageInfo.end_cursor);
  const hasMore = pageInfo.has_next_page === true && Boolean(nextCursor);
  return { medias, nextCursor, hasMore };
}

async function fetchCuratedCategoryMedias(
  category: string,
  page: number,
  videoOnly = false,
): Promise<{ medias: NormalizedMedia[]; hasMore: boolean }> {
  const handles = CURATED_ACCOUNTS[category] || CURATED_ACCOUNTS.recommend;
  const step = videoOnly ? 2 : 1;
  const startIdx = (page - 1) * step;
  if (startIdx < 0 || startIdx >= handles.length) {
    return { medias: [], hasMore: false };
  }

  let lastErr: unknown = null;
  const collected: NormalizedMedia[] = [];
  const seen = new Set<string>();

  const endIdx = Math.min(handles.length, startIdx + step);
  for (let i = startIdx; i < endIdx; i++) {
    try {
      const res = await fetchPublicAccountMedias(handles[i]);
      for (const m of res.medias) {
        if (videoOnly && !m.hasVideo) continue;
        if (!seen.has(m.canonicalId)) {
          seen.add(m.canonicalId);
          collected.push(m);
        }
      }
    } catch (e) {
      lastErr = e;
    }
  }

  if (!collected.length && lastErr) {
    if (lastErr instanceof InsApiError && (lastErr.loginRequired || lastErr.rateLimited)) {
      throw new Error("ins: Instagram 访客接口受限，请导入浏览器 Cookie 登录后继续浏览");
    }
    throw lastErr;
  }

  return {
    medias: collected,
    hasMore: endIdx < handles.length,
  };
}

function nextCursorOf(data: any): { cursor: string; hasMore: boolean } {
  const paging = data?.paging_info || data?.media_grid || {};
  const cursor = trimStr(
    data?.next_max_id ||
    paging?.max_id ||
    paging?.next_max_id ||
    data?.data?.user?.edge_owner_to_timeline_media?.page_info?.end_cursor,
  );
  const moreFlag =
    data?.more_available === true ||
    paging?.more_available === true ||
    paging?.has_more === true ||
    data?.has_more === true ||
    data?.data?.user?.edge_owner_to_timeline_media?.page_info?.has_next_page === true;
  return { cursor, hasMore: Boolean(cursor) && moreFlag };
}

async function loadReelsMedias(page: number): Promise<{ medias: NormalizedMedia[]; hasMore: boolean }> {
  const cursorKey = (p: number) => `ins_reels_cursor:${p}`;
  const cursor = page > 1 ? kvGet(cursorKey(page)) : "";

  if (hasSessionCookie()) {
    if (page === 1 || cursor) {
      try {
        const form: Record<string, string | number | boolean> = {
          target_user_id: "",
          page_size: 12,
          include_feed_video: "true",
        };
        if (cursor) form.max_id = cursor;
        const data = await igRequestJSON("/api/v1/clips/home/", { method: "POST", form });
        const medias = extractMediasFromPayload(data).filter((m) => m.hasVideo);
        const next = nextCursorOf(data);
        if (next.cursor) kvSet(cursorKey(page + 1), next.cursor);
        if (medias.length > 0 || page > 1) {
          return { medias, hasMore: next.hasMore };
        }
      } catch {
      }
    }

    try {
      const data = await igRequestJSON("/api/v1/feed/timeline/", {
        method: "POST",
        form: {
          is_async_ads_rti: "0",
          is_async_ads_double_request: "0",
          rti_delivery_backend: "0",
          is_async_ads_in_headload_enabled: "0",
        },
      });
      const medias = extractMediasFromPayload(data).filter((m) => m.hasVideo);
      if (medias.length > 0) {
        return { medias, hasMore: false };
      }
    } catch {
    }
  }

  return fetchCuratedCategoryMedias("reels", page, true);
}

async function loadExploreMedias(category: string, page: number): Promise<{ medias: NormalizedMedia[]; hasMore: boolean }> {
  const cat = category || "recommend";

  if (cat === "following") {
    if (!hasSessionCookie()) {
      throw new Error("ins: 请先导入 Instagram Cookie 登录以查看关注动态");
    }
    const cursorKey = (p: number) => `ins_following_cursor:${p}`;
    const cursor = page > 1 ? kvGet(cursorKey(page)) : "";
    if (page > 1 && !cursor) return { medias: [], hasMore: false };

    const form: Record<string, string> = {
      is_async_ads_rti: "0",
      is_async_ads_double_request: "0",
      rti_delivery_backend: "0",
      is_async_ads_in_headload_enabled: "0",
    };
    if (cursor) form.max_id = cursor;
    const data = await igRequestJSON("/api/v1/feed/timeline/", { method: "POST", form });
    const medias = extractMediasFromPayload(data);
    const next = nextCursorOf(data);
    if (next.cursor) kvSet(cursorKey(page + 1), next.cursor);
    return { medias, hasMore: next.hasMore };
  }

  if (hasSessionCookie()) {
    const cursorKey = (p: number) => `ins_explore_cursor:${cat}:${p}`;
    const cursor = page > 1 ? kvGet(cursorKey(page)) : "";

    if (cat === "recommend") {
      if (page === 1 || cursor) {
        try {
          const data = await igRequestJSON("/api/v1/discover/web/explore_grid/", {
            query: {
              is_prefetch: "false",
              omit_cover_media: "false",
              module: "explore_popular",
              use_sectional_payload: "true",
              cluster_id: "explore_all:0",
              include_fixed_destinations: "true",
              max_id: cursor || undefined,
            },
          });
          const medias = extractMediasFromPayload(data);
          const next = nextCursorOf(data);
          if (next.cursor) kvSet(cursorKey(page + 1), next.cursor);
          if (medias.length > 0 || page > 1) {
            return { medias, hasMore: next.hasMore };
          }
        } catch {
        }
      }
      try {
        const data = await igRequestJSON("/api/v1/feed/timeline/", {
          method: "POST",
          form: {
            is_async_ads_rti: "0",
            is_async_ads_double_request: "0",
            rti_delivery_backend: "0",
            is_async_ads_in_headload_enabled: "0",
            max_id: cursor || undefined,
          },
        });
        const medias = extractMediasFromPayload(data);
        const next = nextCursorOf(data);
        if (next.cursor) kvSet(cursorKey(page + 1), next.cursor);
        if (medias.length > 0) return { medias, hasMore: next.hasMore };
      } catch {
      }
    } else {
      const tag = CATEGORY_TAGS[cat] || cat;
      try {
        const data = await igRequestJSON("/api/v1/tags/web_info/", {
          query: { tag_name: tag },
        });
        const medias = extractMediasFromPayload(data);
        if (medias.length > 0) {
          return { medias, hasMore: false };
        }
      } catch {
      }
      try {
        const data = await igRequestJSON("/api/v1/fbsearch/web/top_serp/", {
          query: {
            enable_metadata: "true",
            query: tag,
            next_max_id: cursor || undefined,
          },
        });
        const medias = extractMediasFromPayload(data);
        const next = nextCursorOf(data);
        if (next.cursor) kvSet(cursorKey(page + 1), next.cursor);
        if (medias.length > 0) return { medias, hasMore: next.hasMore };
      } catch {
      }
    }
  }

  return fetchCuratedCategoryMedias(cat, page, false);
}

async function userPostsPage(list: string, page: number, mediaType: string): Promise<BrowsePage> {
  const parts = list.split(":");
  const idPart = trimStr(parts[1]);
  const tokenPart = trimStr(parts[2]);
  if (!idPart && !tokenPart) return { cards: [], page, has_more: false };

  let username = "";
  let pk = "";
  if (isDigits(idPart)) {
    pk = idPart;
    if (tokenPart && !isDigits(tokenPart)) username = tokenPart;
  } else {
    username = idPart.replace(/^@/, "");
    if (tokenPart && isDigits(tokenPart)) pk = tokenPart;
  }

  const keyId = username || pk;
  const cursorKey = (p: number) => `ins_user_cursor:${keyId}:${p}`;
  const cursor = page > 1 ? kvGet(cursorKey(page)) : "";
  if (page > 1 && !cursor) return { cards: [], page, has_more: false };

  let lastErr: unknown = null;

  const tryRestFeed = async (): Promise<BrowsePage | null> => {
    const endpoints: string[] = [];
    if (username) endpoints.push(`/api/v1/feed/user/${encodeURIComponent(username)}/username/`);
    if (pk) endpoints.push(`/api/v1/feed/user/${pk}/`);
    for (const ep of endpoints) {
      try {
        const data = await igRequestJSON(ep, {
          query: { count: 12, max_id: cursor || undefined },
        });
        const medias = extractMediasFromPayload(data);
        const next = nextCursorOf(data);
        if (next.cursor) kvSet(cursorKey(page + 1), next.cursor);
        return {
          cards: filterCardsByMediaType(cacheAndMapCards(medias), mediaType),
          page,
          has_more: next.hasMore,
        };
      } catch (e) {
        lastErr = e;
      }
    }
    return null;
  };

  if (hasSessionCookie()) {
    const res = await tryRestFeed();
    if (res) return res;
  }

  if (page === 1 && username) {
    try {
      const res = await fetchPublicAccountMedias(username);
      if (res.nextCursor) kvSet(cursorKey(2), res.nextCursor);
      return {
        cards: filterCardsByMediaType(cacheAndMapCards(res.medias), mediaType),
        page,
        has_more: res.hasMore,
      };
    } catch (e) {
      lastErr = e;
    }
  }

  if (!hasSessionCookie()) {
    const res = await tryRestFeed();
    if (res) return res;
  }

  if (lastErr instanceof InsApiError && lastErr.loginRequired) {
    throw new Error("ins: 获取博主帖子需要登录，请导入 Instagram Cookie");
  }
  if (lastErr) throw lastErr;
  return { cards: [], page, has_more: false };
}

async function mePage(tabRaw: string, page: number, mediaType: string): Promise<BrowsePage> {
  if (!hasSessionCookie()) {
    throw new Error("ins: 请先导入 Instagram Cookie 登录以查看个人内容");
  }
  const tab = tabRaw || "posts";
  const cursorKey = (p: number) => `ins_me_cursor:${tab}:${p}`;
  const cursor = page > 1 ? kvGet(cursorKey(page)) : "";
  if (page > 1 && !cursor) return { cards: [], page, has_more: false };

  let endpoint = "";
  if (tab === "saved") {
    endpoint = "/api/v1/feed/saved/posts/";
  } else if (tab === "liked") {
    endpoint = "/api/v1/feed/liked/";
  } else {
    let uid = getCookie("ds_user_id") || kvGet("ins_auth_user_id");
    if (!uid) {
      const auth = await apiAuthStatus();
      uid = auth.user_id || "";
    }
    if (!uid) throw new Error("ins: 无法识别当前账号 ID，请重新导入完整 Cookie");
    endpoint = `/api/v1/feed/user/${uid}/`;
  }

  const data = await igRequestJSON(endpoint, {
    query: { count: 12, max_id: cursor || undefined },
  });
  const medias = extractMediasFromPayload(data);
  const next = nextCursorOf(data);
  if (next.cursor) kvSet(cursorKey(page + 1), next.cursor);
  return {
    cards: filterCardsByMediaType(cacheAndMapCards(medias), mediaType),
    page,
    has_more: next.hasMore,
  };
}

async function searchPage(query: string, page: number, mediaType: string): Promise<BrowsePage> {
  const cursorKey = (p: number) => `ins_search_cursor:${query}:${p}`;
  const cursor = page > 1 ? kvGet(cursorKey(page)) : "";
  let lastErr: unknown = null;

  if (page === 1 || cursor) {
    try {
      const data = await igRequestJSON("/api/v1/fbsearch/web/top_serp/", {
        query: {
          enable_metadata: "true",
          query,
          next_max_id: cursor || undefined,
        },
      });
      const medias = extractMediasFromPayload(data);
      const next = nextCursorOf(data);
      if (next.cursor) kvSet(cursorKey(page + 1), next.cursor);
      if (medias.length > 0 || page > 1) {
        return {
          cards: filterCardsByMediaType(cacheAndMapCards(medias), mediaType),
          page,
          has_more: next.hasMore,
        };
      }
    } catch (e) {
      lastErr = e;
    }
  }

  if (page === 1) {
    try {
      const top = await igRequestJSON("/api/v1/web/search/topsearch/", {
        query: { context: "blended", query },
      });
      const users: any[] = Array.isArray(top?.users) ? top.users : [];
      const usernames = users
        .map((u) => trimStr(u?.user?.username || u?.username))
        .filter(Boolean)
        .slice(0, 2);
      const collected: NormalizedMedia[] = [];
      const seen = new Set<string>();
      for (const uname of usernames) {
        try {
          const res = await fetchPublicAccountMedias(uname);
          for (const m of res.medias) {
            if (!seen.has(m.canonicalId)) {
              seen.add(m.canonicalId);
              collected.push(m);
            }
          }
        } catch {
        }
      }
      if (collected.length > 0) {
        return {
          cards: filterCardsByMediaType(cacheAndMapCards(collected), mediaType),
          page,
          has_more: false,
        };
      }
    } catch (e) {
      lastErr = e;
    }

    if (/^[A-Za-z0-9._]{2,30}$/.test(query)) {
      try {
        const res = await fetchPublicAccountMedias(query);
        if (res.medias.length > 0) {
          return {
            cards: filterCardsByMediaType(cacheAndMapCards(res.medias), mediaType),
            page,
            has_more: false,
          };
        }
      } catch (e) {
        lastErr = e;
      }
    }
  }

  if (lastErr instanceof InsApiError && lastErr.loginRequired) {
    throw new Error("ins: 搜索需要登录，请导入 Instagram Cookie 或直接输入 @博主 / 帖子链接");
  }
  return { cards: [], page, has_more: false };
}

export async function channels(): Promise<any[]> {
  const auth = await apiAuthStatus();
  return auth.signed_in
    ? [EXPLORE_CHANNEL, VIDEO_CHANNEL, ME_CHANNEL]
    : [EXPLORE_CHANNEL, VIDEO_CHANNEL];
}

export async function homeFeed(cursor: string): Promise<HomeFeed> {
  const c = trimStr(cursor);
  const page = c.startsWith("p:") ? Math.max(1, toInt(c.slice(2)) || 1) : Math.max(1, toInt(c) || 1);
  const res = await loadExploreMedias("recommend", page);
  const cards = cacheAndMapCards(res.medias);
  const sections: FeedSection[] = [];
  if (cards.length > 0) {
    sections.push({ id: "recommend", title: "推荐", cards });
  }
  let reelCards = cards.filter((card) => card.content_kind === "video");
  if (!reelCards.length && page === 1) {
    const reels = await loadReelsMedias(1).catch(() => ({ medias: [] as NormalizedMedia[], hasMore: false }));
    reelCards = cacheAndMapCards(reels.medias);
  }
  if (reelCards.length > 0) {
    sections.push({ id: "reels", title: "Reels", cards: reelCards });
  }
  return {
    sections,
    next_cursor: res.hasMore ? `p:${page + 1}` : undefined,
    has_more: res.hasMore,
  };
}

export async function browseCatalog(q: BrowseQuery): Promise<BrowsePage> {
  const page = Math.max(1, toInt(q?.page) || 1);
  const query = trimStr(q?.query);
  const list = trimStr(q?.filters?.list);
  const mediaType = trimStr(q?.filters?.media_type);

  if (!query && list.startsWith("user:")) {
    return userPostsPage(list, page, mediaType);
  }
  if (!query && q?.kind === "me") {
    return mePage(trimStr(q?.filters?.tab), page, mediaType);
  }
  if (!query && q?.kind === "video") {
    const res = await loadReelsMedias(page);
    return {
      cards: cacheAndMapCards(res.medias),
      page,
      has_more: res.hasMore,
    };
  }
  if (query) {
    if (isPostReference(query)) {
      if (page > 1) return { cards: [], page, has_more: false };
      const { shortcode, pk } = parseWorkID(query);
      const media = await fetchMediaDetail(shortcode, pk, { allowPreviewCache: true });
      putCachedMedia(media, true);
      return {
        cards: filterCardsByMediaType([mediaToCard(media)], mediaType),
        page: 1,
        has_more: false,
      };
    }
    const profileHandle = parseProfileQuery(query);
    if (profileHandle) {
      return userPostsPage(`user:${profileHandle}:`, page, mediaType);
    }
    return searchPage(query, page, mediaType);
  }

  const category = trimStr(q?.filters?.category) || "recommend";
  const res = await loadExploreMedias(category, page);
  const filtered = filterMediasByMediaType(res.medias, mediaType);
  return {
    cards: cacheAndMapCards(filtered),
    page,
    has_more: res.hasMore,
  };
}

export async function shortDramaFeed(_sort: string, cursor: string, limit: number): Promise<ShortDramaFeed> {
  const page = Math.max(1, toInt(cursor) || 1);
  const cap = Math.max(1, toInt(limit) || 12);
  const res = await loadReelsMedias(page);
  const items: ShortDramaItem[] = [];
  for (const m of res.medias) {
    putCachedMedia(m, false);
    const firstVideo = m.slides.find((s) => s.isVideo);
    if (!firstVideo) continue;
    const token = `${m.canonicalId}:${firstVideo.index}`;
    items.push({
      card: mediaToCard(m),
      playback_entry: {
        episode_id: token,
        token,
        display_name: m.title,
        episode_number: 1,
        provider_id: "ig_cdn",
        resolve_required: false,
      },
    });
    if (items.length >= cap) break;
  }
  return {
    items,
    next_cursor: res.hasMore ? String(page + 1) : undefined,
    has_more: res.hasMore,
  };
}

export async function suggest(prefix: string): Promise<Suggestion[]> {
  const kw = trimStr(prefix);
  if (!kw) return [];
  try {
    const data = await igRequestJSON("/api/v1/web/search/topsearch/", {
      query: { context: "blended", query: kw },
    });
    const out: Suggestion[] = [];
    const seen = new Set<string>();
    const users: any[] = Array.isArray(data?.users) ? data.users : [];
    for (const item of users) {
      const u = item?.user || item;
      const username = trimStr(u?.username);
      if (!username) continue;
      const label = "@" + username;
      if (seen.has(label.toLowerCase())) continue;
      seen.add(label.toLowerCase());
      out.push({
        label,
        subtitle: trimStr(u?.full_name) || undefined,
        playable: true,
      });
      if (out.length >= 12) return out;
    }
    const hashtags: any[] = Array.isArray(data?.hashtags) ? data.hashtags : [];
    for (const item of hashtags) {
      const h = item?.hashtag || item;
      const name = trimStr(h?.name);
      if (!name) continue;
      const label = "#" + name;
      if (seen.has(label.toLowerCase())) continue;
      seen.add(label.toLowerCase());
      out.push({
        label,
        subtitle: trimStr(h?.search_result_subtitle) || undefined,
        playable: true,
      });
      if (out.length >= 12) return out;
    }
    return out;
  } catch {
    return [];
  }
}

export async function detail(variantID: string): Promise<WorkDetail> {
  const { shortcode, pk } = parseWorkID(variantID);
  const media = await fetchMediaDetail(shortcode, pk);
  const card = mediaToCard(media);
  const tags = extractHashtags(media.caption);
  const atUsers = extractMentions(media.caption);
  if (tags.length > 0) {
    card.genres = tags.slice(0, 8);
  }

  const imageSlides: GalleryImage[] = [];
  for (const s of media.slides) {
    if (!s.isVideo && s.image?.url) {
      imageSlides.push({
        url: s.image.url,
        width: s.image.width || undefined,
        height: s.image.height || undefined,
      });
    }
  }
  if (!media.hasVideo && !imageSlides.length && media.cover?.url) {
    imageSlides.push({
      url: media.cover.url,
      width: media.cover.width || undefined,
      height: media.cover.height || undefined,
    });
  }

  const out: WorkDetail = {
    card,
    description: media.caption || undefined,
    images: imageSlides.length > 0 ? imageSlides : undefined,
    social: {
      author_id: media.user.username || media.user.pk || undefined,
      author_name: media.user.fullName || media.user.username || undefined,
      author_avatar: media.user.avatarUrl || undefined,
      author_token: media.user.pk || media.user.username || undefined,
      time_text: fmtRelativeTime(media.takenAtSec) || undefined,
      location: media.location || undefined,
      tags: tags.length ? tags : undefined,
      at_users: atUsers.length ? atUsers : undefined,
      likes: media.likeCount || undefined,
      comments: media.commentCount || undefined,
      liked: media.liked || undefined,
      collected: media.saved || undefined,
      following: media.user.following || undefined,
    },
  };

  if (media.hasVideo) {
    const videoSlides = media.slides.filter((s) => s.isVideo);
    out.current_episode_count = videoSlides.length;
    out.total_episode_count = videoSlides.length;
    if (videoSlides.length === 1 && media.durationSec) {
      out.episode_progress_text = fmtDuration(media.durationSec);
    } else if (videoSlides.length > 1) {
      out.episode_progress_text = `${videoSlides.length} 个视频`;
    }
    out.variants = [{ id: "video", title: "视频", remarks: "原画" }];
  }

  return out;
}

export async function episodes(variantID: string, offset: number, limit: number): Promise<EpisodePage> {
  const { shortcode, pk } = parseWorkID(variantID);
  const media = await fetchMediaDetail(shortcode, pk, { allowPreviewCache: true });
  const all = buildEpisodes(media);
  const start = Math.max(0, toInt(offset));
  const lim = Math.max(1, toInt(limit) || 50);
  const slice = all.slice(start, start + lim);
  return {
    episodes: slice,
    offset: start,
    limit: lim,
    total_count: all.length,
    has_more: start + slice.length < all.length,
  };
}

export async function allEpisodes(variantID: string): Promise<EpisodeItem[]> {
  const { shortcode, pk } = parseWorkID(variantID);
  const media = await fetchMediaDetail(shortcode, pk, { allowPreviewCache: true });
  return buildEpisodes(media);
}

export async function resolveEpisode(episodeToken: string): Promise<EpisodeResolve> {
  const { shortcode, pk, slideIndex } = parseWorkID(episodeToken);
  const media = await fetchMediaDetail(shortcode, pk, { allowPreviewCache: true });
  const videoSlides = media.slides.filter((s) => s.isVideo);
  if (!videoSlides.length) {
    throw new Error("ins: 该帖子不包含可播放的视频");
  }

  let videoIdx = 0;
  if (slideIndex !== undefined) {
    const found = videoSlides.findIndex((s) => s.index === slideIndex);
    if (found >= 0) videoIdx = found;
  }
  const targetSlide = videoSlides[videoIdx];
  const lines = buildLineOptions(media, targetSlide.index);
  if (!lines.length) {
    throw new Error("ins: 未解析到可播放的视频流地址");
  }

  const token = `${media.canonicalId}:${targetSlide.index}`;
  const prevSlide = videoIdx > 0 ? videoSlides[videoIdx - 1] : undefined;
  const nextSlide = videoIdx + 1 < videoSlides.length ? videoSlides[videoIdx + 1] : undefined;

  return {
    episode_id: token,
    episode_token: token,
    display_name: videoSlides.length > 1 ? `${media.title} (${videoIdx + 1}/${videoSlides.length})` : media.title,
    episode_number: videoIdx + 1,
    prev_episode_token: prevSlide ? `${media.canonicalId}:${prevSlide.index}` : undefined,
    next_episode_token: nextSlide ? `${media.canonicalId}:${nextSlide.index}` : undefined,
    lines,
  };
}

export async function resolveLine(ticket: string): Promise<LineOption> {
  const ep = await resolveEpisode(ticket);
  if (!ep.lines.length) throw new Error("ins: 未解析到视频线路");
  return ep.lines[0];
}

export async function resolvePlayable(episodeToken: string, preferredProviderID: string): Promise<ResolvedStream> {
  const ep = await resolveEpisode(episodeToken);
  const pref = trimStr(preferredProviderID);
  const pick =
    (pref && ep.lines.find((l) => l.id === pref || l.provider_id === pref || l.quality === pref)) ||
    ep.lines[0];
  if (!pick?.url) {
    throw new Error("ins: 未解析到播放地址");
  }
  return {
    stream_url: pick.url,
    url_kind: pick.url_kind || "mp4",
    lines: ep.lines,
    provider_id: pick.provider_id,
    label: pick.label,
    headers: {
      Referer: IMAGE_REFERER,
    },
  };
}

export async function userProfile(userID: string): Promise<UserProfile> {
  let raw = trimStr(userID);
  if (raw.startsWith("user:")) {
    raw = trimStr(raw.slice(5).split(":")[0]);
  }
  raw = raw.replace(/^@/, "");
  if (!raw) throw new Error("ins: 无效的用户 ID");

  let u: any = null;
  if (isDigits(raw)) {
    const res = await igRequestJSON(`/api/v1/users/${raw}/info/`);
    u = res?.user || null;
  } else {
    const res = await igRequestJSON("/api/v1/users/web_profile_info/", {
      query: { username: raw },
    });
    u = res?.data?.user || res?.user || null;
  }
  if (!u || typeof u !== "object") {
    throw new Error("ins: 未找到该 Instagram 用户");
  }

  const username = trimStr(u.username);
  const pk = trimStr(String(u.pk ?? u.id ?? ""));
  const name = trimStr(u.full_name) || username || raw;
  const avatar = trimStr(
    u.profile_pic_url_hd || u.hd_profile_pic_url_info?.url || u.profile_pic_url,
  );
  const follows = toInt(u.following_count ?? u.edge_follow?.count);
  const fans = toInt(u.follower_count ?? u.edge_followed_by?.count);
  const following = u.friendship_status?.following === true || u.followed_by_viewer === true;

  return {
    id: username || pk || raw,
    name,
    avatar: avatar || undefined,
    red_id: username ? `@${username}` : undefined,
    desc: trimStr(u.biography) || undefined,
    follows: follows || undefined,
    fans: fans || undefined,
    following: following || undefined,
  };
}

export async function comments(
  workID: string,
  cursor: string,
  rootCommentID: string,
  replyCursor: string,
): Promise<CommentsPage> {
  const { shortcode, pk } = parseWorkID(workID);
  if (!pk && !shortcode) {
    return { comments: [], has_more: false };
  }

  if (rootCommentID) {
    try {
      if (!pk) throw new Error("missing pk");
      const data = await igRequestJSON(
        `/api/v1/media/${pk}/comments/${encodeURIComponent(rootCommentID)}/child_comments/`,
        { query: { max_id: trimStr(replyCursor) || undefined } },
      );
      const list: any[] = Array.isArray(data?.child_comments) ? data.child_comments : [];
      const replies: CommentReplyItem[] = [];
      for (const c of list) {
        const mapped = mapRawRestComment(c);
        if (mapped) replies.push({ ...mapped });
      }
      const nextCursor = trimStr(data?.next_max_child_cursor || data?.next_min_child_cursor);
      const hasMore =
        Boolean(nextCursor) &&
        (data?.has_more_tail_child_comments === true || data?.has_more_head_child_comments === true);
      return {
        comments: [],
        root_id: rootCommentID,
        replies,
        reply_cursor: nextCursor || undefined,
        reply_has_more: hasMore,
      };
    } catch {
      const cached = getCachedMedia(shortcode, pk, false);
      const parent = cached?.previewComments.find((c) => c.id === rootCommentID);
      if (parent && parent.previewReplies.length > 0) {
        return {
          comments: [],
          root_id: rootCommentID,
          replies: parent.previewReplies.map((r) => ({ ...mapNormalizedComment(r, false) })),
          reply_has_more: false,
        };
      }
      return { comments: [], root_id: rootCommentID, replies: [], reply_has_more: false };
    }
  }

  try {
    if (!pk) throw new Error("missing pk");
    const data = await igRequestJSON(`/api/v1/media/${pk}/comments/`, {
      query: {
        can_support_threading: "true",
        permalink_enabled: "false",
        min_id: trimStr(cursor) || undefined,
      },
    });
    const list: any[] = Array.isArray(data?.comments) ? data.comments : [];
    const items: CommentItem[] = [];
    for (const c of list) {
      const mapped = mapRawRestComment(c);
      if (mapped) items.push(mapped);
    }
    const nextCursor = trimStr(data?.next_min_id || data?.next_max_id);
    const hasMore =
      Boolean(nextCursor) &&
      data?.has_more_comments !== false &&
      data?.has_more_headload_comments !== false;
    return {
      comments: items,
      cursor: nextCursor || undefined,
      has_more: hasMore,
    };
  } catch (e) {
    let cached = getCachedMedia(shortcode, pk, false);
    if (!cached) {
      cached = await fetchMediaDetail(shortcode, pk).catch(() => null);
    }
    if (cached && cached.previewComments.length > 0) {
      return {
        comments: cached.previewComments.map((c) => mapNormalizedComment(c, true)),
        cursor: cached.previewCommentsCursor,
        has_more: false,
      };
    }
    if (!hasSessionCookie()) {
      return { comments: [], has_more: false };
    }
    throw e;
  }
}

export async function postComment(
  workID: string,
  text: string,
  targetCommentID: string,
): Promise<CommentItem> {
  if (!hasSessionCookie()) {
    throw new Error("ins: 请先导入 Instagram Cookie 登录以发表评论");
  }
  const commentText = trimStr(text);
  if (!commentText) {
    throw new Error("ins: 评论内容不能为空");
  }
  const { pk } = parseWorkID(workID);
  if (!pk) {
    throw new Error("ins: 无效的帖子 ID");
  }

  const form: Record<string, string> = { comment_text: commentText };
  const replyTo = trimStr(targetCommentID);
  if (replyTo) {
    form.replied_to_comment_id = replyTo;
  }

  const data = await igRequestJSON(`/api/v1/web/comments/${pk}/add/`, {
    method: "POST",
    form,
  });
  const mapped = mapRawRestComment(data?.comment || data);
  if (mapped) return mapped;
  return {
    id: trimStr(String(data?.id || data?.pk || "")) || "c_" + Date.now(),
    author: kvGet("ins_auth_nickname") || "我",
    text: commentText,
  };
}

export async function interact(workID: string, action: string, on: boolean): Promise<void> {
  if (!hasSessionCookie()) {
    throw new Error("ins: 请先导入 Instagram Cookie 登录以进行互动");
  }
  switch (action) {
    case "like": {
      const { pk } = parseWorkID(workID);
      if (!pk) throw new Error("ins: 无效的帖子 ID");
      await igRequestJSON(`/api/v1/web/likes/${pk}/${on ? "like" : "unlike"}/`, {
        method: "POST",
      });
      break;
    }
    case "collect": {
      const { pk } = parseWorkID(workID);
      if (!pk) throw new Error("ins: 无效的帖子 ID");
      await igRequestJSON(`/api/v1/web/save/${pk}/${on ? "save" : "unsave"}/`, {
        method: "POST",
      });
      break;
    }
    case "follow": {
      let authorPk = "";
      if (workID.startsWith("user:")) {
        const parts = workID.slice(5).split(":");
        const p0 = trimStr(parts[0]);
        const p1 = trimStr(parts[1]);
        if (isDigits(p0)) {
          authorPk = p0;
        } else if (isDigits(p1)) {
          authorPk = p1;
        } else if (p0) {
          const prof = await igRequestJSON("/api/v1/users/web_profile_info/", {
            query: { username: p0.replace(/^@/, "") },
          });
          authorPk = trimStr(String(prof?.data?.user?.id ?? prof?.user?.pk ?? ""));
        }
      } else {
        const { shortcode, pk } = parseWorkID(workID);
        const media = await fetchMediaDetail(shortcode, pk, { allowPreviewCache: true });
        authorPk = media.user.pk;
        if (!authorPk && media.user.username) {
          const prof = await igRequestJSON("/api/v1/users/web_profile_info/", {
            query: { username: media.user.username },
          });
          authorPk = trimStr(String(prof?.data?.user?.id ?? prof?.user?.pk ?? ""));
        }
      }
      if (!authorPk || !isDigits(authorPk)) {
        throw new Error("ins: 找不到作者 ID");
      }
      await igRequestJSON(`/api/v1/friendships/${on ? "create" : "destroy"}/${authorPk}/`, {
        method: "POST",
        form: {
          container_module: "profile",
          user_id: authorPk,
        },
      });
      break;
    }
    default:
      throw new Error(`ins: 不支持的互动操作 ${action}`);
  }
  clearMediaCache();
}

export async function authStatus(): Promise<AuthInfo> {
  const s = await apiAuthStatus();
  return {
    signed_in: s.signed_in,
    user_id: s.user_id,
    nickname: s.nickname,
  };
}

export function importCookie(raw: string): void {
  apiImportCookie(raw);
}

export function logout(): void {
  apiLogout();
}
