// DIBUAT OTOMATIS oleh tool/gen_api.dart dari backend/api/openapi.yaml (Model). Jangan diubah langsung.
// ignore_for_file: constant_identifier_names, prefer_null_aware_operators, unnecessary_cast, use_null_aware_elements

enum CreateEvidenceUploadRequestContentType {
  imageJpeg('image/jpeg'),
  imagePng('image/png'),
  imageWebp('image/webp'),
  /// Nilai yang belum dikenal aplikasi versi ini.
  unknown('');

  const CreateEvidenceUploadRequestContentType(this.json);
  final String json;

  static CreateEvidenceUploadRequestContentType fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);
}

enum DeviceInfoPlatform {
  android('ANDROID'),
  /// Nilai yang belum dikenal aplikasi versi ini.
  unknown('');

  const DeviceInfoPlatform(this.json);
  final String json;

  static DeviceInfoPlatform fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);
}

enum ErrorCode {
  authRequired('AUTH_REQUIRED'),
  authInvalid('AUTH_INVALID'),
  forbidden('FORBIDDEN'),
  accountBlocked('ACCOUNT_BLOCKED'),
  notFound('NOT_FOUND'),
  validationFailed('VALIDATION_FAILED'),
  rateLimited('RATE_LIMITED'),
  idempotencyKeyReused('IDEMPOTENCY_KEY_REUSED'),
  stateConflict('STATE_CONFLICT'),
  otpInvalid('OTP_INVALID'),
  otpExpired('OTP_EXPIRED'),
  otpLocked('OTP_LOCKED'),
  otpSendFailed('OTP_SEND_FAILED'),
  otpTokenInvalid('OTP_TOKEN_INVALID'),
  phoneAlreadyRegistered('PHONE_ALREADY_REGISTERED'),
  activeRedemptionExists('ACTIVE_REDEMPTION_EXISTS'),
  linkNotAllowed('LINK_NOT_ALLOWED'),
  pointsInsufficient('POINTS_INSUFFICIENT'),
  priceChanged('PRICE_CHANGED'),
  outOfStock('OUT_OF_STOCK'),
  rewardNotAvailable('REWARD_NOT_AVAILABLE'),
  notForCategory('NOT_FOR_CATEGORY'),
  pendingCorrection('PENDING_CORRECTION'),
  accountNotVerified('ACCOUNT_NOT_VERIFIED'),
  doNeedsReview('DO_NEEDS_REVIEW'),
  doNotInReview('DO_NOT_IN_REVIEW'),
  insufficientBalance('INSUFFICIENT_BALANCE'),
  makerCannotApprove('MAKER_CANNOT_APPROVE'),
  approvalAlreadyPending('APPROVAL_ALREADY_PENDING'),
  settingRequired('SETTING_REQUIRED'),
  exportTooLarge('EXPORT_TOO_LARGE'),
  draftExists('DRAFT_EXISTS'),
  programEnded('PROGRAM_ENDED'),
  programOverlap('PROGRAM_OVERLAP'),
  fieldLocked('FIELD_LOCKED'),
  programNotReady('PROGRAM_NOT_READY'),
  noChanges('NO_CHANGES'),
  ruleDatePassed('RULE_DATE_PASSED'),
  ruleAfterEnd('RULE_AFTER_END'),
  exclusionOverlap('EXCLUSION_OVERLAP'),
  notReady('NOT_READY'),
  accurateUnavailable('ACCURATE_UNAVAILABLE'),
  accurateAuthError('ACCURATE_AUTH_ERROR'),
  accurateDisconnected('ACCURATE_DISCONNECTED'),
  internalError('INTERNAL_ERROR'),
  /// Nilai yang belum dikenal aplikasi versi ini.
  unknown('');

  const ErrorCode(this.json);
  final String json;

  static ErrorCode fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);
}

enum GetRewardResponseDataAvailabilityState {
  available('AVAILABLE'),
  insufficientPoints('INSUFFICIENT_POINTS'),
  outOfStock('OUT_OF_STOCK'),
  notForCategory('NOT_FOR_CATEGORY'),
  pendingCorrection('PENDING_CORRECTION'),
  accountNotVerified('ACCOUNT_NOT_VERIFIED'),
  /// Nilai yang belum dikenal aplikasi versi ini.
  unknown('');

  const GetRewardResponseDataAvailabilityState(this.json);
  final String json;

  static GetRewardResponseDataAvailabilityState fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);
}

enum GetRewardResponseDataStockStatus {
  inStock('IN_STOCK'),
  low('LOW'),
  outOfStock('OUT_OF_STOCK'),
  /// Nilai yang belum dikenal aplikasi versi ini.
  unknown('');

  const GetRewardResponseDataStockStatus(this.json);
  final String json;

  static GetRewardResponseDataStockStatus fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);
}

enum LinkResultResult {
  linked('LINKED'),
  pending('PENDING'),
  needsDatabaseChoice('NEEDS_DATABASE_CHOICE'),
  notFound('NOT_FOUND'),
  /// Nilai yang belum dikenal aplikasi versi ini.
  unknown('');

  const LinkResultResult(this.json);
  final String json;

  static LinkResultResult fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);
}

enum ListDevicesResponseDataItemPlatform {
  android('ANDROID'),
  /// Nilai yang belum dikenal aplikasi versi ini.
  unknown('');

  const ListDevicesResponseDataItemPlatform(this.json);
  final String json;

  static ListDevicesResponseDataItemPlatform fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);
}

enum ListRedemptionsGroup {
  ongoing('ONGOING'),
  done('DONE'),
  /// Nilai yang belum dikenal aplikasi versi ini.
  unknown('');

  const ListRedemptionsGroup(this.json);
  final String json;

  static ListRedemptionsGroup fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);
}

enum MemberCustomerLinkStatus {
  pendingVerification('PENDING_VERIFICATION'),
  waitingMemberDocument('WAITING_MEMBER_DOCUMENT'),
  linked('LINKED'),
  rejected('REJECTED'),
  suspended('SUSPENDED'),
  unlinked('UNLINKED'),
  /// Nilai yang belum dikenal aplikasi versi ini.
  unknown('');

  const MemberCustomerLinkStatus(this.json);
  final String json;

  static MemberCustomerLinkStatus fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);
}

enum MemberLedgerEntryBucket {
  pending('PENDING'),
  available('AVAILABLE'),
  debt('DEBT'),
  /// Nilai yang belum dikenal aplikasi versi ini.
  unknown('');

  const MemberLedgerEntryBucket(this.json);
  final String json;

  static MemberLedgerEntryBucket fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);
}

enum MemberLedgerEntryEntryType {
  earning('EARNING'),
  activation('ACTIVATION'),
  deactivation('DEACTIVATION'),
  redemption('REDEMPTION'),
  redemptionReversal('REDEMPTION_REVERSAL'),
  bonus('BONUS'),
  adjustment('ADJUSTMENT'),
  reversal('REVERSAL'),
  expiration('EXPIRATION'),
  debtRecorded('DEBT_RECORDED'),
  debtOffset('DEBT_OFFSET'),
  forfeiture('FORFEITURE'),
  /// Nilai yang belum dikenal aplikasi versi ini.
  unknown('');

  const MemberLedgerEntryEntryType(this.json);
  final String json;

  static MemberLedgerEntryEntryType fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);
}

enum MemberNotificationCategory {
  pointsTransactions('POINTS_TRANSACTIONS'),
  redemption('REDEMPTION'),
  programInfo('PROGRAM_INFO'),
  /// Nilai yang belum dikenal aplikasi versi ini.
  unknown('');

  const MemberNotificationCategory(this.json);
  final String json;

  static MemberNotificationCategory fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);
}

enum MemberNotificationTargetScreen {
  transaction('TRANSACTION'),
  redemption('REDEMPTION'),
  customerLink('CUSTOMER_LINK'),
  points('POINTS'),
  reward('REWARD'),
  /// Nilai yang belum dikenal aplikasi versi ini.
  unknown('');

  const MemberNotificationTargetScreen(this.json);
  final String json;

  static MemberNotificationTargetScreen fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);
}

enum MemberProfileAccountStatus {
  registered('REGISTERED'),
  pendingVerification('PENDING_VERIFICATION'),
  verified('VERIFIED'),
  rejected('REJECTED'),
  suspended('SUSPENDED'),
  /// Nilai yang belum dikenal aplikasi versi ini.
  unknown('');

  const MemberProfileAccountStatus(this.json);
  final String json;

  static MemberProfileAccountStatus fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);
}

enum MemberPromotionKind {
  banner('BANNER'),
  info('INFO'),
  /// Nilai yang belum dikenal aplikasi versi ini.
  unknown('');

  const MemberPromotionKind(this.json);
  final String json;

  static MemberPromotionKind fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);
}

enum MemberRewardAvailabilityState {
  available('AVAILABLE'),
  insufficientPoints('INSUFFICIENT_POINTS'),
  outOfStock('OUT_OF_STOCK'),
  notForCategory('NOT_FOR_CATEGORY'),
  pendingCorrection('PENDING_CORRECTION'),
  accountNotVerified('ACCOUNT_NOT_VERIFIED'),
  /// Nilai yang belum dikenal aplikasi versi ini.
  unknown('');

  const MemberRewardAvailabilityState(this.json);
  final String json;

  static MemberRewardAvailabilityState fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);
}

enum MemberRewardStockStatus {
  inStock('IN_STOCK'),
  low('LOW'),
  outOfStock('OUT_OF_STOCK'),
  /// Nilai yang belum dikenal aplikasi versi ini.
  unknown('');

  const MemberRewardStockStatus(this.json);
  final String json;

  static MemberRewardStockStatus fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);
}

enum MemberTransactionDetailCorrectionReason {
  returnValue('RETURN'),
  doRevised('DO_REVISED'),
  doCancelled('DO_CANCELLED'),
  manual('MANUAL'),
  /// Nilai yang belum dikenal aplikasi versi ini.
  unknown('');

  const MemberTransactionDetailCorrectionReason(this.json);
  final String json;

  static MemberTransactionDetailCorrectionReason fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);
}

enum MemberTransactionDetailHoldReason {
  databaseDeactivated('DATABASE_DEACTIVATED'),
  mappingConflict('MAPPING_CONFLICT'),
  /// Nilai yang belum dikenal aplikasi versi ini.
  unknown('');

  const MemberTransactionDetailHoldReason(this.json);
  final String json;

  static MemberTransactionDetailHoldReason fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);
}

enum MemberTransactionDetailTimelineItemStep {
  invoiceIssued('INVOICE_ISSUED'),
  invoicePaid('INVOICE_PAID'),
  adminValidated('ADMIN_VALIDATED'),
  pointsAvailable('POINTS_AVAILABLE'),
  /// Nilai yang belum dikenal aplikasi versi ini.
  unknown('');

  const MemberTransactionDetailTimelineItemStep(this.json);
  final String json;

  static MemberTransactionDetailTimelineItemStep fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);
}

enum MemberTransactionStatus {
  pending('PENDING'),
  onHold('ON_HOLD'),
  available('AVAILABLE'),
  corrected('CORRECTED'),
  cancelled('CANCELLED'),
  /// Nilai yang belum dikenal aplikasi versi ini.
  unknown('');

  const MemberTransactionStatus(this.json);
  final String json;

  static MemberTransactionStatus fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);
}

enum PointCalculationRounding {
  savings('SAVINGS'),
  /// Nilai yang belum dikenal aplikasi versi ini.
  unknown('');

  const PointCalculationRounding(this.json);
  final String json;

  static PointCalculationRounding fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);
}

enum PointHistoryBucket {
  pending('PENDING'),
  available('AVAILABLE'),
  /// Nilai yang belum dikenal aplikasi versi ini.
  unknown('');

  const PointHistoryBucket(this.json);
  final String json;

  static PointHistoryBucket fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);
}

enum PointSummaryRedeemBlockedReason {
  accountNotVerified('ACCOUNT_NOT_VERIFIED'),
  pendingCorrection('PENDING_CORRECTION'),
  /// Nilai yang belum dikenal aplikasi versi ini.
  unknown('');

  const PointSummaryRedeemBlockedReason(this.json);
  final String json;

  static PointSummaryRedeemBlockedReason fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);
}

enum RedemptionStatus {
  requested('REQUESTED'),
  approved('APPROVED'),
  processing('PROCESSING'),
  shipped('SHIPPED'),
  completed('COMPLETED'),
  rejected('REJECTED'),
  cancelled('CANCELLED'),
  /// Nilai yang belum dikenal aplikasi versi ini.
  unknown('');

  const RedemptionStatus(this.json);
  final String json;

  static RedemptionStatus fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);
}

enum SendOtpRequestChannel {
  primary('PRIMARY'),
  sms('SMS'),
  /// Nilai yang belum dikenal aplikasi versi ini.
  unknown('');

  const SendOtpRequestChannel(this.json);
  final String json;

  static SendOtpRequestChannel fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);
}

enum SendOtpRequestPurpose {
  auth('AUTH'),
  changePhone('CHANGE_PHONE'),
  deleteAccount('DELETE_ACCOUNT'),
  /// Nilai yang belum dikenal aplikasi versi ini.
  unknown('');

  const SendOtpRequestPurpose(this.json);
  final String json;

  static SendOtpRequestPurpose fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);
}

enum UploadTicketMethod {
  put('PUT'),
  /// Nilai yang belum dikenal aplikasi versi ini.
  unknown('');

  const UploadTicketMethod(this.json);
  final String json;

  static UploadTicketMethod fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);
}

enum VerifyOtpResponseDataAccountState {
  newValue('NEW'),
  existing('EXISTING'),
  blocked('BLOCKED'),
  /// Nilai yang belum dikenal aplikasi versi ini.
  unknown('');

  const VerifyOtpResponseDataAccountState(this.json);
  final String json;

  static VerifyOtpResponseDataAccountState fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);
}

class CancelRedemptionResponse {
  const CancelRedemptionResponse({
    required this.data,
  });

  final MemberRedemption data;

  factory CancelRedemptionResponse.fromJson(Map<String, dynamic> j) => CancelRedemptionResponse(
      data: MemberRedemption.fromJson(j['data'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'data': data.toJson(),
      };
}

/// Perusahaan = database Accurate. Nama dari alias Accurate (tidak hardcode).
class CompanyRef {
  const CompanyRef({
    required this.databaseId,
    required this.name,
  });

  final String databaseId;
  final String name;

  factory CompanyRef.fromJson(Map<String, dynamic> j) => CompanyRef(
      databaseId: j['database_id'] as String,
      name: j['name'] as String,
    );

  Map<String, dynamic> toJson() => {
      'database_id': databaseId,
      'name': name,
      };
}

class CreateEvidenceUploadRequest {
  const CreateEvidenceUploadRequest({
    required this.contentType,
    required this.sizeBytes,
  });

  final CreateEvidenceUploadRequestContentType contentType;
  final int sizeBytes;

  static const sizeBytesMinimum = 1;
  static const sizeBytesMaximum = 5242880;

  factory CreateEvidenceUploadRequest.fromJson(Map<String, dynamic> j) => CreateEvidenceUploadRequest(
      contentType: CreateEvidenceUploadRequestContentType.fromJson(j['content_type'] as String),
      sizeBytes: (j['size_bytes'] as num).toInt(),
    );

  Map<String, dynamic> toJson() => {
      'content_type': contentType.json,
      'size_bytes': sizeBytes,
      };
}

class CreateEvidenceUploadResponse {
  const CreateEvidenceUploadResponse({
    required this.data,
  });

  final UploadTicket data;

  factory CreateEvidenceUploadResponse.fromJson(Map<String, dynamic> j) => CreateEvidenceUploadResponse(
      data: UploadTicket.fromJson(j['data'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'data': data.toJson(),
      };
}

class CursorMeta {
  const CursorMeta({
    required this.nextCursor,
  });

  final String? nextCursor;

  factory CursorMeta.fromJson(Map<String, dynamic> j) => CursorMeta(
      nextCursor: j['next_cursor'] == null ? null : j['next_cursor'] as String,
    );

  Map<String, dynamic> toJson() => {
      'next_cursor': nextCursor == null ? null : nextCursor!,
      };
}

class DeactivateRequest {
  const DeactivateRequest({
    required this.otpToken,
    required this.acknowledged,
  });

  final String otpToken;
  final bool acknowledged;

  factory DeactivateRequest.fromJson(Map<String, dynamic> j) => DeactivateRequest(
      otpToken: j['otp_token'] as String,
      acknowledged: j['acknowledged'] as bool,
    );

  Map<String, dynamic> toJson() => {
      'otp_token': otpToken,
      'acknowledged': acknowledged,
      };
}

class DeactivationPreviewResponse {
  const DeactivationPreviewResponse({
    required this.data,
  });

  final DeactivationPreviewResponseData data;

  factory DeactivationPreviewResponse.fromJson(Map<String, dynamic> j) => DeactivationPreviewResponse(
      data: DeactivationPreviewResponseData.fromJson(j['data'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'data': data.toJson(),
      };
}

class DeactivationPreviewResponseData {
  const DeactivationPreviewResponseData({
    required this.availablePoints,
    required this.pendingPoints,
    required this.linkedAccountsCount,
    required this.activeRedemptionsCount,
    required this.canDeactivate,
  });

  final int availablePoints;
  final int pendingPoints;
  final int linkedAccountsCount;
  final int activeRedemptionsCount;
  /// false jika ada penukaran berjalan (M-27 ditahan)
  final bool canDeactivate;

  static const linkedAccountsCountMinimum = 0;
  static const activeRedemptionsCountMinimum = 0;

  factory DeactivationPreviewResponseData.fromJson(Map<String, dynamic> j) => DeactivationPreviewResponseData(
      availablePoints: (j['available_points'] as num).toInt(),
      pendingPoints: (j['pending_points'] as num).toInt(),
      linkedAccountsCount: (j['linked_accounts_count'] as num).toInt(),
      activeRedemptionsCount: (j['active_redemptions_count'] as num).toInt(),
      canDeactivate: j['can_deactivate'] as bool,
    );

  Map<String, dynamic> toJson() => {
      'available_points': availablePoints,
      'pending_points': pendingPoints,
      'linked_accounts_count': linkedAccountsCount,
      'active_redemptions_count': activeRedemptionsCount,
      'can_deactivate': canDeactivate,
      };
}

class DeviceInfo {
  const DeviceInfo({
    required this.deviceId,
    required this.platform,
    this.appVersion,
  });

  final String deviceId;
  final DeviceInfoPlatform platform;
  final String? appVersion;

  static const deviceIdMinLength = 8;
  static const deviceIdMaxLength = 200;
  static const appVersionMaxLength = 40;

  factory DeviceInfo.fromJson(Map<String, dynamic> j) => DeviceInfo(
      deviceId: j['device_id'] as String,
      platform: DeviceInfoPlatform.fromJson(j['platform'] as String),
      appVersion: j['app_version'] == null ? null : j['app_version'] as String,
    );

  Map<String, dynamic> toJson() => {
      'device_id': deviceId,
      'platform': platform.json,
      if (appVersion != null) 'app_version': appVersion!,
      };
}

class ErrorEnvelope {
  const ErrorEnvelope({
    required this.error,
    required this.requestId,
  });

  final ErrorEnvelopeError error;
  final String requestId;

  factory ErrorEnvelope.fromJson(Map<String, dynamic> j) => ErrorEnvelope(
      error: ErrorEnvelopeError.fromJson(j['error'] as Map<String, dynamic>),
      requestId: j['request_id'] as String,
    );

  Map<String, dynamic> toJson() => {
      'error': error.toJson(),
      'request_id': requestId,
      };
}

class ErrorEnvelopeError {
  const ErrorEnvelopeError({
    required this.code,
    required this.message,
    this.details,
  });

  final ErrorCode code;
  /// Untuk log dan developer; teks layar dibuat aplikasi dari code
  final String message;
  final Map<String, dynamic>? details;

  factory ErrorEnvelopeError.fromJson(Map<String, dynamic> j) => ErrorEnvelopeError(
      code: ErrorCode.fromJson(j['code'] as String),
      message: j['message'] as String,
      details: j['details'] == null ? null : (j['details'] as Map).cast<String, dynamic>(),
    );

  Map<String, dynamic> toJson() => {
      'code': code.json,
      'message': message,
      if (details != null) 'details': details!,
      };
}

class GetCustomerLinkResponse {
  const GetCustomerLinkResponse({
    required this.data,
  });

  final MemberCustomerLink data;

  factory GetCustomerLinkResponse.fromJson(Map<String, dynamic> j) => GetCustomerLinkResponse(
      data: MemberCustomerLink.fromJson(j['data'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'data': data.toJson(),
      };
}

class GetNotificationPreferencesResponse {
  const GetNotificationPreferencesResponse({
    required this.data,
  });

  final NotificationPreferences data;

  factory GetNotificationPreferencesResponse.fromJson(Map<String, dynamic> j) => GetNotificationPreferencesResponse(
      data: NotificationPreferences.fromJson(j['data'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'data': data.toJson(),
      };
}

class GetPointsResponse {
  const GetPointsResponse({
    required this.data,
  });

  final PointSummary data;

  factory GetPointsResponse.fromJson(Map<String, dynamic> j) => GetPointsResponse(
      data: PointSummary.fromJson(j['data'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'data': data.toJson(),
      };
}

class GetProfileResponse {
  const GetProfileResponse({
    required this.data,
  });

  final MemberProfile data;

  factory GetProfileResponse.fromJson(Map<String, dynamic> j) => GetProfileResponse(
      data: MemberProfile.fromJson(j['data'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'data': data.toJson(),
      };
}

class GetRedemptionResponse {
  const GetRedemptionResponse({
    required this.data,
  });

  final MemberRedemptionDetail data;

  factory GetRedemptionResponse.fromJson(Map<String, dynamic> j) => GetRedemptionResponse(
      data: MemberRedemptionDetail.fromJson(j['data'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'data': data.toJson(),
      };
}

class GetRewardResponse {
  const GetRewardResponse({
    required this.data,
  });

  final GetRewardResponseData data;

  factory GetRewardResponse.fromJson(Map<String, dynamic> j) => GetRewardResponse(
      data: GetRewardResponseData.fromJson(j['data'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'data': data.toJson(),
      };
}

class GetRewardResponseData {
  const GetRewardResponseData({
    required this.id,
    required this.name,
    this.category,
    required this.requiredPoints,
    required this.imageUrl,
    this.stockStatus,
    required this.availability,
    this.description,
    this.terms,
  });

  final String id;
  final String name;
  final GetRewardResponseDataCategory? category;
  final int requiredPoints;
  final String? imageUrl;
  final GetRewardResponseDataStockStatus? stockStatus;
  final GetRewardResponseDataAvailability availability;
  final String? description;
  final String? terms;

  factory GetRewardResponseData.fromJson(Map<String, dynamic> j) => GetRewardResponseData(
      id: j['id'] as String,
      name: j['name'] as String,
      category: j['category'] == null ? null : GetRewardResponseDataCategory.fromJson(j['category'] as Map<String, dynamic>),
      requiredPoints: (j['required_points'] as num).toInt(),
      imageUrl: j['image_url'] == null ? null : j['image_url'] as String,
      stockStatus: j['stock_status'] == null ? null : GetRewardResponseDataStockStatus.fromJson(j['stock_status'] as String),
      availability: GetRewardResponseDataAvailability.fromJson(j['availability'] as Map<String, dynamic>),
      description: j['description'] == null ? null : j['description'] as String,
      terms: j['terms'] == null ? null : j['terms'] as String,
    );

  Map<String, dynamic> toJson() => {
      'id': id,
      'name': name,
      if (category != null) 'category': category!.toJson(),
      'required_points': requiredPoints,
      'image_url': imageUrl == null ? null : imageUrl!,
      if (stockStatus != null) 'stock_status': stockStatus!.json,
      'availability': availability.toJson(),
      if (description != null) 'description': description!,
      if (terms != null) 'terms': terms!,
      };
}

class GetRewardResponseDataAvailability {
  const GetRewardResponseDataAvailability({
    required this.state,
    this.shortfallPoints,
    this.targetCategories,
    this.targetCategoryNames,
  });

  final GetRewardResponseDataAvailabilityState state;
  /// "Kurang 115.000 poin lagi"
  final int? shortfallPoints;
  final List<String>? targetCategories;
  /// Nama tampilan target_categories
  final List<String>? targetCategoryNames;

  factory GetRewardResponseDataAvailability.fromJson(Map<String, dynamic> j) => GetRewardResponseDataAvailability(
      state: GetRewardResponseDataAvailabilityState.fromJson(j['state'] as String),
      shortfallPoints: j['shortfall_points'] == null ? null : (j['shortfall_points'] as num).toInt(),
      targetCategories: j['target_categories'] == null ? null : (j['target_categories'] as List).map((e) => e as String).toList(),
      targetCategoryNames: j['target_category_names'] == null ? null : (j['target_category_names'] as List).map((e) => e as String).toList(),
    );

  Map<String, dynamic> toJson() => {
      'state': state.json,
      if (shortfallPoints != null) 'shortfall_points': shortfallPoints!,
      if (targetCategories != null) 'target_categories': targetCategories!.map((e) => e).toList(),
      if (targetCategoryNames != null) 'target_category_names': targetCategoryNames!.map((e) => e).toList(),
      };
}

class GetRewardResponseDataCategory {
  const GetRewardResponseDataCategory({
    this.id,
    this.name,
  });

  final String? id;
  final String? name;

  factory GetRewardResponseDataCategory.fromJson(Map<String, dynamic> j) => GetRewardResponseDataCategory(
      id: j['id'] == null ? null : j['id'] as String,
      name: j['name'] == null ? null : j['name'] as String,
    );

  Map<String, dynamic> toJson() => {
      if (id != null) 'id': id!,
      if (name != null) 'name': name!,
      };
}

class GetSupportResponse {
  const GetSupportResponse({
    required this.data,
  });

  final MemberSupport data;

  factory GetSupportResponse.fromJson(Map<String, dynamic> j) => GetSupportResponse(
      data: MemberSupport.fromJson(j['data'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'data': data.toJson(),
      };
}

class GetTransactionResponse {
  const GetTransactionResponse({
    required this.data,
  });

  final MemberTransactionDetail data;

  factory GetTransactionResponse.fromJson(Map<String, dynamic> j) => GetTransactionResponse(
      data: MemberTransactionDetail.fromJson(j['data'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'data': data.toJson(),
      };
}

class LeaderboardEntry {
  const LeaderboardEntry({
    required this.rank,
    required this.memberId,
    required this.name,
    required this.points,
  });

  final int rank;
  final String memberId;
  final String name;
  final int points;

  static const rankMinimum = 1;

  factory LeaderboardEntry.fromJson(Map<String, dynamic> j) => LeaderboardEntry(
      rank: (j['rank'] as num).toInt(),
      memberId: j['member_id'] as String,
      name: j['name'] as String,
      points: (j['points'] as num).toInt(),
    );

  Map<String, dynamic> toJson() => {
      'rank': rank,
      'member_id': memberId,
      'name': name,
      'points': points,
      };
}

class LeaderboardResponse {
  const LeaderboardResponse({
    required this.data,
    required this.meta,
  });

  final LeaderboardResponseData data;
  final PageMeta meta;

  factory LeaderboardResponse.fromJson(Map<String, dynamic> j) => LeaderboardResponse(
      data: LeaderboardResponseData.fromJson(j['data'] as Map<String, dynamic>),
      meta: PageMeta.fromJson(j['meta'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'data': data.toJson(),
      'meta': meta.toJson(),
      };
}

class LeaderboardResponseData {
  const LeaderboardResponseData({
    required this.year,
    required this.rankings,
    required this.me,
  });

  final int year;
  final List<LeaderboardEntry> rankings;
  final LeaderboardEntry? me;

  factory LeaderboardResponseData.fromJson(Map<String, dynamic> j) => LeaderboardResponseData(
      year: (j['year'] as num).toInt(),
      rankings: (j['rankings'] as List).map((e) => LeaderboardEntry.fromJson(e as Map<String, dynamic>)).toList(),
      me: j['me'] == null ? null : LeaderboardEntry.fromJson(j['me'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'year': year,
      'rankings': rankings.map((e) => e.toJson()).toList(),
      'me': me == null ? null : me!.toJson(),
      };
}

class LinkByPhoneRequest {
  const LinkByPhoneRequest({
    required this.candidateIds,
  });

  final List<String> candidateIds;

  static const candidateIdsMinItems = 1;
  static const candidateIdsMaxItems = 20;

  factory LinkByPhoneRequest.fromJson(Map<String, dynamic> j) => LinkByPhoneRequest(
      candidateIds: (j['candidate_ids'] as List).map((e) => e as String).toList(),
    );

  Map<String, dynamic> toJson() => {
      'candidate_ids': candidateIds.map((e) => e).toList(),
      };
}

class LinkByPhoneResponse {
  const LinkByPhoneResponse({
    required this.data,
  });

  final List<LinkResult> data;

  factory LinkByPhoneResponse.fromJson(Map<String, dynamic> j) => LinkByPhoneResponse(
      data: (j['data'] as List).map((e) => LinkResult.fromJson(e as Map<String, dynamic>)).toList(),
    );

  Map<String, dynamic> toJson() => {
      'data': data.map((e) => e.toJson()).toList(),
      };
}

class LinkResult {
  const LinkResult({
    required this.result,
    this.link,
    this.databaseChoices,
  });

  final LinkResultResult result;
  final MemberCustomerLink? link;
  final List<CompanyRef>? databaseChoices;

  factory LinkResult.fromJson(Map<String, dynamic> j) => LinkResult(
      result: LinkResultResult.fromJson(j['result'] as String),
      link: j['link'] == null ? null : MemberCustomerLink.fromJson(j['link'] as Map<String, dynamic>),
      databaseChoices: j['database_choices'] == null ? null : (j['database_choices'] as List).map((e) => CompanyRef.fromJson(e as Map<String, dynamic>)).toList(),
    );

  Map<String, dynamic> toJson() => {
      'result': result.json,
      if (link != null) 'link': link!.toJson(),
      if (databaseChoices != null) 'database_choices': databaseChoices!.map((e) => e.toJson()).toList(),
      };
}

class ListCustomerLinksResponse {
  const ListCustomerLinksResponse({
    required this.data,
  });

  final List<MemberCustomerLink> data;

  factory ListCustomerLinksResponse.fromJson(Map<String, dynamic> j) => ListCustomerLinksResponse(
      data: (j['data'] as List).map((e) => MemberCustomerLink.fromJson(e as Map<String, dynamic>)).toList(),
    );

  Map<String, dynamic> toJson() => {
      'data': data.map((e) => e.toJson()).toList(),
      };
}

class ListDevicesResponse {
  const ListDevicesResponse({
    required this.data,
  });

  final List<ListDevicesResponseDataItem> data;

  factory ListDevicesResponse.fromJson(Map<String, dynamic> j) => ListDevicesResponse(
      data: (j['data'] as List).map((e) => ListDevicesResponseDataItem.fromJson(e as Map<String, dynamic>)).toList(),
    );

  Map<String, dynamic> toJson() => {
      'data': data.map((e) => e.toJson()).toList(),
      };
}

class ListDevicesResponseDataItem {
  const ListDevicesResponseDataItem({
    required this.deviceId,
    required this.platform,
    this.appVersion,
    this.lastSeenAt,
    required this.isCurrent,
  });

  final String deviceId;
  final ListDevicesResponseDataItemPlatform platform;
  final String? appVersion;
  final DateTime? lastSeenAt;
  final bool isCurrent;

  factory ListDevicesResponseDataItem.fromJson(Map<String, dynamic> j) => ListDevicesResponseDataItem(
      deviceId: j['device_id'] as String,
      platform: ListDevicesResponseDataItemPlatform.fromJson(j['platform'] as String),
      appVersion: j['app_version'] == null ? null : j['app_version'] as String,
      lastSeenAt: j['last_seen_at'] == null ? null : DateTime.parse(j['last_seen_at'] as String),
      isCurrent: j['is_current'] as bool,
    );

  Map<String, dynamic> toJson() => {
      'device_id': deviceId,
      'platform': platform.json,
      if (appVersion != null) 'app_version': appVersion!,
      if (lastSeenAt != null) 'last_seen_at': lastSeenAt!.toUtc().toIso8601String(),
      'is_current': isCurrent,
      };
}

class ListNotificationsResponse {
  const ListNotificationsResponse({
    required this.data,
    required this.meta,
  });

  final List<MemberNotification> data;
  final ListNotificationsResponseMeta meta;

  factory ListNotificationsResponse.fromJson(Map<String, dynamic> j) => ListNotificationsResponse(
      data: (j['data'] as List).map((e) => MemberNotification.fromJson(e as Map<String, dynamic>)).toList(),
      meta: ListNotificationsResponseMeta.fromJson(j['meta'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'data': data.map((e) => e.toJson()).toList(),
      'meta': meta.toJson(),
      };
}

class ListNotificationsResponseMeta {
  const ListNotificationsResponseMeta({
    required this.nextCursor,
    required this.unreadCount,
  });

  final String? nextCursor;
  final int unreadCount;

  static const unreadCountMinimum = 0;

  factory ListNotificationsResponseMeta.fromJson(Map<String, dynamic> j) => ListNotificationsResponseMeta(
      nextCursor: j['next_cursor'] == null ? null : j['next_cursor'] as String,
      unreadCount: (j['unread_count'] as num).toInt(),
    );

  Map<String, dynamic> toJson() => {
      'next_cursor': nextCursor == null ? null : nextCursor!,
      'unread_count': unreadCount,
      };
}

class ListPromotionsResponse {
  const ListPromotionsResponse({
    required this.data,
  });

  final List<MemberPromotion> data;

  factory ListPromotionsResponse.fromJson(Map<String, dynamic> j) => ListPromotionsResponse(
      data: (j['data'] as List).map((e) => MemberPromotion.fromJson(e as Map<String, dynamic>)).toList(),
    );

  Map<String, dynamic> toJson() => {
      'data': data.map((e) => e.toJson()).toList(),
      };
}

class ListRedemptionsResponse {
  const ListRedemptionsResponse({
    required this.data,
    required this.meta,
  });

  final List<MemberRedemption> data;
  final CursorMeta meta;

  factory ListRedemptionsResponse.fromJson(Map<String, dynamic> j) => ListRedemptionsResponse(
      data: (j['data'] as List).map((e) => MemberRedemption.fromJson(e as Map<String, dynamic>)).toList(),
      meta: CursorMeta.fromJson(j['meta'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'data': data.map((e) => e.toJson()).toList(),
      'meta': meta.toJson(),
      };
}

class ListRewardsResponse {
  const ListRewardsResponse({
    required this.data,
    required this.meta,
  });

  final List<MemberReward> data;
  final CursorMeta meta;

  factory ListRewardsResponse.fromJson(Map<String, dynamic> j) => ListRewardsResponse(
      data: (j['data'] as List).map((e) => MemberReward.fromJson(e as Map<String, dynamic>)).toList(),
      meta: CursorMeta.fromJson(j['meta'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'data': data.map((e) => e.toJson()).toList(),
      'meta': meta.toJson(),
      };
}

class ListTransactionsResponse {
  const ListTransactionsResponse({
    required this.data,
    required this.meta,
  });

  final List<MemberTransactionSummary> data;
  final CursorMeta meta;

  factory ListTransactionsResponse.fromJson(Map<String, dynamic> j) => ListTransactionsResponse(
      data: (j['data'] as List).map((e) => MemberTransactionSummary.fromJson(e as Map<String, dynamic>)).toList(),
      meta: CursorMeta.fromJson(j['meta'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'data': data.map((e) => e.toJson()).toList(),
      'meta': meta.toJson(),
      };
}

class LoginRequest {
  const LoginRequest({
    required this.phoneE164,
    required this.password,
    required this.device,
  });

  final String phoneE164;
  final String password;
  final DeviceInfo device;

  static const passwordMinLength = 1;
  static const passwordMaxLength = 200;

  factory LoginRequest.fromJson(Map<String, dynamic> j) => LoginRequest(
      phoneE164: j['phone_e164'] as String,
      password: j['password'] as String,
      device: DeviceInfo.fromJson(j['device'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'phone_e164': phoneE164,
      'password': password,
      'device': device.toJson(),
      };
}

class LoginResponse {
  const LoginResponse({
    required this.data,
  });

  final MemberSession data;

  factory LoginResponse.fromJson(Map<String, dynamic> j) => LoginResponse(
      data: MemberSession.fromJson(j['data'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'data': data.toJson(),
      };
}

class MemberCustomerLink {
  const MemberCustomerLink({
    required this.id,
    required this.company,
    this.customerNo,
    this.customerName,
    required this.status,
    required this.submittedAt,
    this.linkedAt,
    this.documentRequest,
    this.rejectedReasonLabel,
  });

  final String id;
  final CompanyRef company;
  final String? customerNo;
  final String? customerName;
  /// Konflik dan HP bersama tetap tampil PENDING_VERIFICATION (RG-7)
  final MemberCustomerLinkStatus status;
  final DateTime submittedAt;
  final DateTime? linkedAt;
  final MemberCustomerLinkDocumentRequest? documentRequest;
  final String? rejectedReasonLabel;

  factory MemberCustomerLink.fromJson(Map<String, dynamic> j) => MemberCustomerLink(
      id: j['id'] as String,
      company: CompanyRef.fromJson(j['company'] as Map<String, dynamic>),
      customerNo: j['customer_no'] == null ? null : j['customer_no'] as String,
      customerName: j['customer_name'] == null ? null : j['customer_name'] as String,
      status: MemberCustomerLinkStatus.fromJson(j['status'] as String),
      submittedAt: DateTime.parse(j['submitted_at'] as String),
      linkedAt: j['linked_at'] == null ? null : DateTime.parse(j['linked_at'] as String),
      documentRequest: j['document_request'] == null ? null : MemberCustomerLinkDocumentRequest.fromJson(j['document_request'] as Map<String, dynamic>),
      rejectedReasonLabel: j['rejected_reason_label'] == null ? null : j['rejected_reason_label'] as String,
    );

  Map<String, dynamic> toJson() => {
      'id': id,
      'company': company.toJson(),
      if (customerNo != null) 'customer_no': customerNo!,
      if (customerName != null) 'customer_name': customerName!,
      'status': status.json,
      'submitted_at': submittedAt.toUtc().toIso8601String(),
      if (linkedAt != null) 'linked_at': linkedAt!.toUtc().toIso8601String(),
      if (documentRequest != null) 'document_request': documentRequest!.toJson(),
      if (rejectedReasonLabel != null) 'rejected_reason_label': rejectedReasonLabel!,
      };
}

class MemberCustomerLinkDocumentRequest {
  const MemberCustomerLinkDocumentRequest({
    this.message,
    this.dueAt,
  });

  final String? message;
  final DateTime? dueAt;

  factory MemberCustomerLinkDocumentRequest.fromJson(Map<String, dynamic> j) => MemberCustomerLinkDocumentRequest(
      message: j['message'] == null ? null : j['message'] as String,
      dueAt: j['due_at'] == null ? null : DateTime.parse(j['due_at'] as String),
    );

  Map<String, dynamic> toJson() => {
      if (message != null) 'message': message!,
      if (dueAt != null) 'due_at': dueAt!.toUtc().toIso8601String(),
      };
}

class MemberLedgerEntry {
  const MemberLedgerEntry({
    required this.id,
    required this.entryType,
    required this.bucket,
    required this.points,
    required this.balanceAfter,
    required this.createdAt,
    this.transaction,
    this.redemption,
    this.relatedDocumentNo,
  });

  final String id;
  final MemberLedgerEntryEntryType entryType;
  final MemberLedgerEntryBucket bucket;
  final int points;
  /// Saldo berjalan bucket ini (M-14)
  final int balanceAfter;
  final DateTime createdAt;
  final MemberLedgerEntryTransaction? transaction;
  final MemberLedgerEntryRedemption? redemption;
  /// mis. No. Retur
  final String? relatedDocumentNo;

  factory MemberLedgerEntry.fromJson(Map<String, dynamic> j) => MemberLedgerEntry(
      id: j['id'] as String,
      entryType: MemberLedgerEntryEntryType.fromJson(j['entry_type'] as String),
      bucket: MemberLedgerEntryBucket.fromJson(j['bucket'] as String),
      points: (j['points'] as num).toInt(),
      balanceAfter: (j['balance_after'] as num).toInt(),
      createdAt: DateTime.parse(j['created_at'] as String),
      transaction: j['transaction'] == null ? null : MemberLedgerEntryTransaction.fromJson(j['transaction'] as Map<String, dynamic>),
      redemption: j['redemption'] == null ? null : MemberLedgerEntryRedemption.fromJson(j['redemption'] as Map<String, dynamic>),
      relatedDocumentNo: j['related_document_no'] == null ? null : j['related_document_no'] as String,
    );

  Map<String, dynamic> toJson() => {
      'id': id,
      'entry_type': entryType.json,
      'bucket': bucket.json,
      'points': points,
      'balance_after': balanceAfter,
      'created_at': createdAt.toUtc().toIso8601String(),
      if (transaction != null) 'transaction': transaction!.toJson(),
      if (redemption != null) 'redemption': redemption!.toJson(),
      if (relatedDocumentNo != null) 'related_document_no': relatedDocumentNo!,
      };
}

class MemberLedgerEntryRedemption {
  const MemberLedgerEntryRedemption({
    this.id,
    this.redemptionNumber,
  });

  final String? id;
  final String? redemptionNumber;

  factory MemberLedgerEntryRedemption.fromJson(Map<String, dynamic> j) => MemberLedgerEntryRedemption(
      id: j['id'] == null ? null : j['id'] as String,
      redemptionNumber: j['redemption_number'] == null ? null : j['redemption_number'] as String,
    );

  Map<String, dynamic> toJson() => {
      if (id != null) 'id': id!,
      if (redemptionNumber != null) 'redemption_number': redemptionNumber!,
      };
}

class MemberLedgerEntryTransaction {
  const MemberLedgerEntryTransaction({
    this.id,
    this.doNumber,
    this.company,
  });

  final String? id;
  final String? doNumber;
  final CompanyRef? company;

  factory MemberLedgerEntryTransaction.fromJson(Map<String, dynamic> j) => MemberLedgerEntryTransaction(
      id: j['id'] == null ? null : j['id'] as String,
      doNumber: j['do_number'] == null ? null : j['do_number'] as String,
      company: j['company'] == null ? null : CompanyRef.fromJson(j['company'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      if (id != null) 'id': id!,
      if (doNumber != null) 'do_number': doNumber!,
      if (company != null) 'company': company!.toJson(),
      };
}

class MemberNotification {
  const MemberNotification({
    required this.id,
    required this.category,
    required this.type,
    required this.title,
    required this.body,
    this.target,
    required this.createdAt,
    required this.read,
  });

  final String id;
  final MemberNotificationCategory category;
  final String type;
  final String title;
  final String body;
  /// Layar tujuan saat diketuk (ID publik saja)
  final MemberNotificationTarget? target;
  final DateTime createdAt;
  final bool read;

  factory MemberNotification.fromJson(Map<String, dynamic> j) => MemberNotification(
      id: j['id'] as String,
      category: MemberNotificationCategory.fromJson(j['category'] as String),
      type: j['type'] as String,
      title: j['title'] as String,
      body: j['body'] as String,
      target: j['target'] == null ? null : MemberNotificationTarget.fromJson(j['target'] as Map<String, dynamic>),
      createdAt: DateTime.parse(j['created_at'] as String),
      read: j['read'] as bool,
    );

  Map<String, dynamic> toJson() => {
      'id': id,
      'category': category.json,
      'type': type,
      'title': title,
      'body': body,
      if (target != null) 'target': target!.toJson(),
      'created_at': createdAt.toUtc().toIso8601String(),
      'read': read,
      };
}

/// Layar tujuan saat diketuk (ID publik saja)
class MemberNotificationTarget {
  const MemberNotificationTarget({
    this.screen,
    this.id,
  });

  final MemberNotificationTargetScreen? screen;
  final String? id;

  factory MemberNotificationTarget.fromJson(Map<String, dynamic> j) => MemberNotificationTarget(
      screen: j['screen'] == null ? null : MemberNotificationTargetScreen.fromJson(j['screen'] as String),
      id: j['id'] == null ? null : j['id'] as String,
    );

  Map<String, dynamic> toJson() => {
      if (screen != null) 'screen': screen!.json,
      if (id != null) 'id': id!,
      };
}

class MemberProfile {
  const MemberProfile({
    required this.id,
    required this.membershipNumber,
    required this.name,
    required this.phoneMasked,
    this.email,
    required this.category,
    required this.categoryName,
    required this.accountStatus,
    this.companyName,
    this.picName,
    this.address,
    this.distributionArea,
    required this.joinedAt,
    required this.customerLinksSummary,
  });

  final String id;
  final String membershipNumber;
  final String name;
  /// mis. +62812••••0001
  final String phoneMasked;
  final String? email;
  final String category;
  /// Nama tampilan kategori (dokumen 51 KM-4)
  final String categoryName;
  final MemberProfileAccountStatus accountStatus;
  final String? companyName;
  final String? picName;
  final String? address;
  final String? distributionArea;
  final DateTime joinedAt;
  final MemberProfileCustomerLinksSummary customerLinksSummary;

  factory MemberProfile.fromJson(Map<String, dynamic> j) => MemberProfile(
      id: j['id'] as String,
      membershipNumber: j['membership_number'] as String,
      name: j['name'] as String,
      phoneMasked: j['phone_masked'] as String,
      email: j['email'] == null ? null : j['email'] as String,
      category: j['category'] as String,
      categoryName: j['category_name'] as String,
      accountStatus: MemberProfileAccountStatus.fromJson(j['account_status'] as String),
      companyName: j['company_name'] == null ? null : j['company_name'] as String,
      picName: j['pic_name'] == null ? null : j['pic_name'] as String,
      address: j['address'] == null ? null : j['address'] as String,
      distributionArea: j['distribution_area'] == null ? null : j['distribution_area'] as String,
      joinedAt: DateTime.parse(j['joined_at'] as String),
      customerLinksSummary: MemberProfileCustomerLinksSummary.fromJson(j['customer_links_summary'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'id': id,
      'membership_number': membershipNumber,
      'name': name,
      'phone_masked': phoneMasked,
      if (email != null) 'email': email!,
      'category': category,
      'category_name': categoryName,
      'account_status': accountStatus.json,
      if (companyName != null) 'company_name': companyName!,
      if (picName != null) 'pic_name': picName!,
      if (address != null) 'address': address!,
      if (distributionArea != null) 'distribution_area': distributionArea!,
      'joined_at': joinedAt.toUtc().toIso8601String(),
      'customer_links_summary': customerLinksSummary.toJson(),
      };
}

class MemberProfileCustomerLinksSummary {
  const MemberProfileCustomerLinksSummary({
    required this.linked,
    required this.pending,
    required this.waitingDocument,
    required this.suspended,
  });

  final int linked;
  final int pending;
  final int waitingDocument;
  final int suspended;

  static const linkedMinimum = 0;
  static const pendingMinimum = 0;
  static const waitingDocumentMinimum = 0;
  static const suspendedMinimum = 0;

  factory MemberProfileCustomerLinksSummary.fromJson(Map<String, dynamic> j) => MemberProfileCustomerLinksSummary(
      linked: (j['linked'] as num).toInt(),
      pending: (j['pending'] as num).toInt(),
      waitingDocument: (j['waiting_document'] as num).toInt(),
      suspended: (j['suspended'] as num).toInt(),
    );

  Map<String, dynamic> toJson() => {
      'linked': linked,
      'pending': pending,
      'waiting_document': waitingDocument,
      'suspended': suspended,
      };
}

class MemberPromotion {
  const MemberPromotion({
    required this.id,
    required this.kind,
    required this.title,
    required this.body,
    required this.imageUrl,
    required this.startAt,
    required this.endAt,
  });

  final String id;
  final MemberPromotionKind kind;
  final String title;
  final String? body;
  /// Alamat publik /promotion-images/{name}
  final String? imageUrl;
  final DateTime? startAt;
  final DateTime? endAt;

  factory MemberPromotion.fromJson(Map<String, dynamic> j) => MemberPromotion(
      id: j['id'] as String,
      kind: MemberPromotionKind.fromJson(j['kind'] as String),
      title: j['title'] as String,
      body: j['body'] == null ? null : j['body'] as String,
      imageUrl: j['image_url'] == null ? null : j['image_url'] as String,
      startAt: j['start_at'] == null ? null : DateTime.parse(j['start_at'] as String),
      endAt: j['end_at'] == null ? null : DateTime.parse(j['end_at'] as String),
    );

  Map<String, dynamic> toJson() => {
      'id': id,
      'kind': kind.json,
      'title': title,
      'body': body == null ? null : body!,
      'image_url': imageUrl == null ? null : imageUrl!,
      'start_at': startAt == null ? null : startAt!.toUtc().toIso8601String(),
      'end_at': endAt == null ? null : endAt!.toUtc().toIso8601String(),
      };
}

class MemberRedemption {
  const MemberRedemption({
    required this.id,
    required this.redemptionNumber,
    required this.rewardName,
    this.rewardImageUrl,
    required this.pointsUsed,
    required this.status,
    required this.requestedAt,
    required this.canCancel,
  });

  final String id;
  final String redemptionNumber;
  final String rewardName;
  final String? rewardImageUrl;
  final int pointsUsed;
  final RedemptionStatus status;
  final DateTime requestedAt;
  final bool canCancel;

  factory MemberRedemption.fromJson(Map<String, dynamic> j) => MemberRedemption(
      id: j['id'] as String,
      redemptionNumber: j['redemption_number'] as String,
      rewardName: j['reward_name'] as String,
      rewardImageUrl: j['reward_image_url'] == null ? null : j['reward_image_url'] as String,
      pointsUsed: (j['points_used'] as num).toInt(),
      status: RedemptionStatus.fromJson(j['status'] as String),
      requestedAt: DateTime.parse(j['requested_at'] as String),
      canCancel: j['can_cancel'] as bool,
    );

  Map<String, dynamic> toJson() => {
      'id': id,
      'redemption_number': redemptionNumber,
      'reward_name': rewardName,
      if (rewardImageUrl != null) 'reward_image_url': rewardImageUrl!,
      'points_used': pointsUsed,
      'status': status.json,
      'requested_at': requestedAt.toUtc().toIso8601String(),
      'can_cancel': canCancel,
      };
}

class MemberRedemptionDetail {
  const MemberRedemptionDetail({
    required this.id,
    required this.redemptionNumber,
    required this.rewardName,
    this.rewardImageUrl,
    required this.pointsUsed,
    required this.status,
    required this.requestedAt,
    required this.canCancel,
    this.shippingAddress,
    this.courier,
    this.trackingNumber,
    this.rejectedReasonLabel,
    this.pointsRefunded,
    required this.history,
  });

  final String id;
  final String redemptionNumber;
  final String rewardName;
  final String? rewardImageUrl;
  final int pointsUsed;
  final RedemptionStatus status;
  final DateTime requestedAt;
  final bool canCancel;
  final ShippingAddress? shippingAddress;
  final String? courier;
  final String? trackingNumber;
  final String? rejectedReasonLabel;
  final int? pointsRefunded;
  final List<MemberRedemptionDetailHistoryItem> history;

  factory MemberRedemptionDetail.fromJson(Map<String, dynamic> j) => MemberRedemptionDetail(
      id: j['id'] as String,
      redemptionNumber: j['redemption_number'] as String,
      rewardName: j['reward_name'] as String,
      rewardImageUrl: j['reward_image_url'] == null ? null : j['reward_image_url'] as String,
      pointsUsed: (j['points_used'] as num).toInt(),
      status: RedemptionStatus.fromJson(j['status'] as String),
      requestedAt: DateTime.parse(j['requested_at'] as String),
      canCancel: j['can_cancel'] as bool,
      shippingAddress: j['shipping_address'] == null ? null : ShippingAddress.fromJson(j['shipping_address'] as Map<String, dynamic>),
      courier: j['courier'] == null ? null : j['courier'] as String,
      trackingNumber: j['tracking_number'] == null ? null : j['tracking_number'] as String,
      rejectedReasonLabel: j['rejected_reason_label'] == null ? null : j['rejected_reason_label'] as String,
      pointsRefunded: j['points_refunded'] == null ? null : (j['points_refunded'] as num).toInt(),
      history: (j['history'] as List).map((e) => MemberRedemptionDetailHistoryItem.fromJson(e as Map<String, dynamic>)).toList(),
    );

  Map<String, dynamic> toJson() => {
      'id': id,
      'redemption_number': redemptionNumber,
      'reward_name': rewardName,
      if (rewardImageUrl != null) 'reward_image_url': rewardImageUrl!,
      'points_used': pointsUsed,
      'status': status.json,
      'requested_at': requestedAt.toUtc().toIso8601String(),
      'can_cancel': canCancel,
      if (shippingAddress != null) 'shipping_address': shippingAddress!.toJson(),
      if (courier != null) 'courier': courier!,
      if (trackingNumber != null) 'tracking_number': trackingNumber!,
      if (rejectedReasonLabel != null) 'rejected_reason_label': rejectedReasonLabel!,
      if (pointsRefunded != null) 'points_refunded': pointsRefunded!,
      'history': history.map((e) => e.toJson()).toList(),
      };
}

class MemberRedemptionDetailHistoryItem {
  const MemberRedemptionDetailHistoryItem({
    required this.status,
    required this.at,
  });

  final RedemptionStatus status;
  final DateTime at;

  factory MemberRedemptionDetailHistoryItem.fromJson(Map<String, dynamic> j) => MemberRedemptionDetailHistoryItem(
      status: RedemptionStatus.fromJson(j['status'] as String),
      at: DateTime.parse(j['at'] as String),
    );

  Map<String, dynamic> toJson() => {
      'status': status.json,
      'at': at.toUtc().toIso8601String(),
      };
}

class MemberReward {
  const MemberReward({
    required this.id,
    required this.name,
    this.category,
    required this.requiredPoints,
    required this.imageUrl,
    this.stockStatus,
    required this.availability,
  });

  final String id;
  final String name;
  final MemberRewardCategory? category;
  final int requiredPoints;
  final String? imageUrl;
  final MemberRewardStockStatus? stockStatus;
  final MemberRewardAvailability availability;

  factory MemberReward.fromJson(Map<String, dynamic> j) => MemberReward(
      id: j['id'] as String,
      name: j['name'] as String,
      category: j['category'] == null ? null : MemberRewardCategory.fromJson(j['category'] as Map<String, dynamic>),
      requiredPoints: (j['required_points'] as num).toInt(),
      imageUrl: j['image_url'] == null ? null : j['image_url'] as String,
      stockStatus: j['stock_status'] == null ? null : MemberRewardStockStatus.fromJson(j['stock_status'] as String),
      availability: MemberRewardAvailability.fromJson(j['availability'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'id': id,
      'name': name,
      if (category != null) 'category': category!.toJson(),
      'required_points': requiredPoints,
      'image_url': imageUrl == null ? null : imageUrl!,
      if (stockStatus != null) 'stock_status': stockStatus!.json,
      'availability': availability.toJson(),
      };
}

class MemberRewardAvailability {
  const MemberRewardAvailability({
    required this.state,
    this.shortfallPoints,
    this.targetCategories,
    this.targetCategoryNames,
  });

  final MemberRewardAvailabilityState state;
  /// "Kurang 115.000 poin lagi"
  final int? shortfallPoints;
  final List<String>? targetCategories;
  /// Nama tampilan target_categories
  final List<String>? targetCategoryNames;

  factory MemberRewardAvailability.fromJson(Map<String, dynamic> j) => MemberRewardAvailability(
      state: MemberRewardAvailabilityState.fromJson(j['state'] as String),
      shortfallPoints: j['shortfall_points'] == null ? null : (j['shortfall_points'] as num).toInt(),
      targetCategories: j['target_categories'] == null ? null : (j['target_categories'] as List).map((e) => e as String).toList(),
      targetCategoryNames: j['target_category_names'] == null ? null : (j['target_category_names'] as List).map((e) => e as String).toList(),
    );

  Map<String, dynamic> toJson() => {
      'state': state.json,
      if (shortfallPoints != null) 'shortfall_points': shortfallPoints!,
      if (targetCategories != null) 'target_categories': targetCategories!.map((e) => e).toList(),
      if (targetCategoryNames != null) 'target_category_names': targetCategoryNames!.map((e) => e).toList(),
      };
}

class MemberRewardCategory {
  const MemberRewardCategory({
    this.id,
    this.name,
  });

  final String? id;
  final String? name;

  factory MemberRewardCategory.fromJson(Map<String, dynamic> j) => MemberRewardCategory(
      id: j['id'] == null ? null : j['id'] as String,
      name: j['name'] == null ? null : j['name'] as String,
    );

  Map<String, dynamic> toJson() => {
      if (id != null) 'id': id!,
      if (name != null) 'name': name!,
      };
}

class MemberSession {
  const MemberSession({
    required this.accessToken,
    required this.accessTokenExpiresAt,
    required this.refreshToken,
    required this.member,
  });

  final String accessToken;
  final DateTime accessTokenExpiresAt;
  final String refreshToken;
  final MemberProfile member;

  factory MemberSession.fromJson(Map<String, dynamic> j) => MemberSession(
      accessToken: j['access_token'] as String,
      accessTokenExpiresAt: DateTime.parse(j['access_token_expires_at'] as String),
      refreshToken: j['refresh_token'] as String,
      member: MemberProfile.fromJson(j['member'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'access_token': accessToken,
      'access_token_expires_at': accessTokenExpiresAt.toUtc().toIso8601String(),
      'refresh_token': refreshToken,
      'member': member.toJson(),
      };
}

class MemberSupport {
  const MemberSupport({
    required this.csPhone,
    required this.csHours,
  });

  /// E.164, mis. +6281211112222
  final String? csPhone;
  final String? csHours;

  factory MemberSupport.fromJson(Map<String, dynamic> j) => MemberSupport(
      csPhone: j['cs_phone'] == null ? null : j['cs_phone'] as String,
      csHours: j['cs_hours'] == null ? null : j['cs_hours'] as String,
    );

  Map<String, dynamic> toJson() => {
      'cs_phone': csPhone == null ? null : csPhone!,
      'cs_hours': csHours == null ? null : csHours!,
      };
}

class MemberTransactionDetail {
  const MemberTransactionDetail({
    required this.id,
    required this.doNumber,
    required this.transDate,
    required this.company,
    required this.status,
    required this.points,
    this.originalPoints,
    required this.lines,
    required this.calculation,
    required this.timeline,
    this.correction,
    this.holdReason,
    required this.pointHistory,
  });

  final String id;
  final String doNumber;
  final String transDate;
  final CompanyRef company;
  final MemberTransactionStatus status;
  /// Poin bersih DO ini (target saat ini)
  final int points;
  /// Diisi jika dikoreksi/dibatalkan (dicoret di layar)
  final int? originalPoints;
  /// Hanya baris produk program
  final List<MemberTransactionDetailLinesItem> lines;
  final PointCalculation calculation;
  /// Langkah menuju "siap ditukar"; isi mengikuti activation_basis program (OBD-04)
  final List<MemberTransactionDetailTimelineItem> timeline;
  final MemberTransactionDetailCorrection? correction;
  /// Tidak menyebut nama database (RDB-5)
  final MemberTransactionDetailHoldReason? holdReason;
  final List<MemberLedgerEntry> pointHistory;

  factory MemberTransactionDetail.fromJson(Map<String, dynamic> j) => MemberTransactionDetail(
      id: j['id'] as String,
      doNumber: j['do_number'] as String,
      transDate: j['trans_date'] as String,
      company: CompanyRef.fromJson(j['company'] as Map<String, dynamic>),
      status: MemberTransactionStatus.fromJson(j['status'] as String),
      points: (j['points'] as num).toInt(),
      originalPoints: j['original_points'] == null ? null : (j['original_points'] as num).toInt(),
      lines: (j['lines'] as List).map((e) => MemberTransactionDetailLinesItem.fromJson(e as Map<String, dynamic>)).toList(),
      calculation: PointCalculation.fromJson(j['calculation'] as Map<String, dynamic>),
      timeline: (j['timeline'] as List).map((e) => MemberTransactionDetailTimelineItem.fromJson(e as Map<String, dynamic>)).toList(),
      correction: j['correction'] == null ? null : MemberTransactionDetailCorrection.fromJson(j['correction'] as Map<String, dynamic>),
      holdReason: j['hold_reason'] == null ? null : MemberTransactionDetailHoldReason.fromJson(j['hold_reason'] as String),
      pointHistory: (j['point_history'] as List).map((e) => MemberLedgerEntry.fromJson(e as Map<String, dynamic>)).toList(),
    );

  Map<String, dynamic> toJson() => {
      'id': id,
      'do_number': doNumber,
      'trans_date': transDate,
      'company': company.toJson(),
      'status': status.json,
      'points': points,
      if (originalPoints != null) 'original_points': originalPoints!,
      'lines': lines.map((e) => e.toJson()).toList(),
      'calculation': calculation.toJson(),
      'timeline': timeline.map((e) => e.toJson()).toList(),
      if (correction != null) 'correction': correction!.toJson(),
      if (holdReason != null) 'hold_reason': holdReason!.json,
      'point_history': pointHistory.map((e) => e.toJson()).toList(),
      };
}

class MemberTransactionDetailCorrection {
  const MemberTransactionDetailCorrection({
    this.reason,
    this.documentNo,
  });

  final MemberTransactionDetailCorrectionReason? reason;
  final String? documentNo;

  factory MemberTransactionDetailCorrection.fromJson(Map<String, dynamic> j) => MemberTransactionDetailCorrection(
      reason: j['reason'] == null ? null : MemberTransactionDetailCorrectionReason.fromJson(j['reason'] as String),
      documentNo: j['document_no'] == null ? null : j['document_no'] as String,
    );

  Map<String, dynamic> toJson() => {
      if (reason != null) 'reason': reason!.json,
      if (documentNo != null) 'document_no': documentNo!,
      };
}

class MemberTransactionDetailLinesItem {
  const MemberTransactionDetailLinesItem({
    required this.itemName,
    required this.quantity,
    this.unitName,
    required this.eligibleAmount,
  });

  final String itemName;
  final String quantity;
  final String? unitName;
  final String eligibleAmount;

  factory MemberTransactionDetailLinesItem.fromJson(Map<String, dynamic> j) => MemberTransactionDetailLinesItem(
      itemName: j['item_name'] as String,
      quantity: j['quantity'] as String,
      unitName: j['unit_name'] == null ? null : j['unit_name'] as String,
      eligibleAmount: j['eligible_amount'] as String,
    );

  Map<String, dynamic> toJson() => {
      'item_name': itemName,
      'quantity': quantity,
      if (unitName != null) 'unit_name': unitName!,
      'eligible_amount': eligibleAmount,
      };
}

class MemberTransactionDetailTimelineItem {
  const MemberTransactionDetailTimelineItem({
    required this.step,
    required this.done,
    this.at,
  });

  /// Sejak V-1 langkah pertama selalu INVOICE_ISSUED (dokumen poin = faktur)
  final MemberTransactionDetailTimelineItemStep step;
  final bool done;
  final DateTime? at;

  factory MemberTransactionDetailTimelineItem.fromJson(Map<String, dynamic> j) => MemberTransactionDetailTimelineItem(
      step: MemberTransactionDetailTimelineItemStep.fromJson(j['step'] as String),
      done: j['done'] as bool,
      at: j['at'] == null ? null : DateTime.parse(j['at'] as String),
    );

  Map<String, dynamic> toJson() => {
      'step': step.json,
      'done': done,
      if (at != null) 'at': at!.toUtc().toIso8601String(),
      };
}

class MemberTransactionSummary {
  const MemberTransactionSummary({
    required this.id,
    required this.doNumber,
    required this.transDate,
    required this.company,
    required this.status,
    required this.points,
    this.originalPoints,
  });

  final String id;
  final String doNumber;
  final String transDate;
  final CompanyRef company;
  final MemberTransactionStatus status;
  /// Poin bersih DO ini (target saat ini)
  final int points;
  /// Diisi jika dikoreksi/dibatalkan (dicoret di layar)
  final int? originalPoints;

  factory MemberTransactionSummary.fromJson(Map<String, dynamic> j) => MemberTransactionSummary(
      id: j['id'] as String,
      doNumber: j['do_number'] as String,
      transDate: j['trans_date'] as String,
      company: CompanyRef.fromJson(j['company'] as Map<String, dynamic>),
      status: MemberTransactionStatus.fromJson(j['status'] as String),
      points: (j['points'] as num).toInt(),
      originalPoints: j['original_points'] == null ? null : (j['original_points'] as num).toInt(),
    );

  Map<String, dynamic> toJson() => {
      'id': id,
      'do_number': doNumber,
      'trans_date': transDate,
      'company': company.toJson(),
      'status': status.json,
      'points': points,
      if (originalPoints != null) 'original_points': originalPoints!,
      };
}

class NetworkResponse {
  const NetworkResponse({
    required this.data,
  });

  final NetworkResponseData data;

  factory NetworkResponse.fromJson(Map<String, dynamic> j) => NetworkResponse(
      data: NetworkResponseData.fromJson(j['data'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'data': data.toJson(),
      };
}

class NetworkResponseData {
  const NetworkResponseData({
    this.distributor,
    this.agents,
  });

  final NetworkResponseDataDistributor? distributor;
  final List<NetworkResponseDataAgentsItem>? agents;

  factory NetworkResponseData.fromJson(Map<String, dynamic> j) => NetworkResponseData(
      distributor: j['distributor'] == null ? null : NetworkResponseDataDistributor.fromJson(j['distributor'] as Map<String, dynamic>),
      agents: j['agents'] == null ? null : (j['agents'] as List).map((e) => NetworkResponseDataAgentsItem.fromJson(e as Map<String, dynamic>)).toList(),
    );

  Map<String, dynamic> toJson() => {
      if (distributor != null) 'distributor': distributor!.toJson(),
      if (agents != null) 'agents': agents!.map((e) => e.toJson()).toList(),
      };
}

class NetworkResponseDataAgentsItem {
  const NetworkResponseDataAgentsItem({
    this.name,
    this.since,
  });

  final String? name;
  final String? since;

  factory NetworkResponseDataAgentsItem.fromJson(Map<String, dynamic> j) => NetworkResponseDataAgentsItem(
      name: j['name'] == null ? null : j['name'] as String,
      since: j['since'] == null ? null : j['since'] as String,
    );

  Map<String, dynamic> toJson() => {
      if (name != null) 'name': name!,
      if (since != null) 'since': since!,
      };
}

class NetworkResponseDataDistributor {
  const NetworkResponseDataDistributor({
    this.name,
    this.since,
  });

  final String? name;
  final String? since;

  factory NetworkResponseDataDistributor.fromJson(Map<String, dynamic> j) => NetworkResponseDataDistributor(
      name: j['name'] == null ? null : j['name'] as String,
      since: j['since'] == null ? null : j['since'] as String,
    );

  Map<String, dynamic> toJson() => {
      if (name != null) 'name': name!,
      if (since != null) 'since': since!,
      };
}

/// RN-1. PROGRAM_INFO mati sampai member menyalakan (RN-2).
class NotificationPreferences {
  const NotificationPreferences({
    required this.pointsTransactions,
    required this.redemption,
    required this.programInfo,
  });

  final bool pointsTransactions;
  final bool redemption;
  final bool programInfo;

  factory NotificationPreferences.fromJson(Map<String, dynamic> j) => NotificationPreferences(
      pointsTransactions: j['points_transactions'] as bool,
      redemption: j['redemption'] as bool,
      programInfo: j['program_info'] as bool,
    );

  Map<String, dynamic> toJson() => {
      'points_transactions': pointsTransactions,
      'redemption': redemption,
      'program_info': programInfo,
      };
}

class PageMeta {
  const PageMeta({
    required this.page,
    required this.pageSize,
    required this.total,
  });

  final int page;
  final int pageSize;
  final int total;

  static const pageMinimum = 1;
  static const pageSizeMinimum = 1;
  static const totalMinimum = 0;

  factory PageMeta.fromJson(Map<String, dynamic> j) => PageMeta(
      page: (j['page'] as num).toInt(),
      pageSize: (j['page_size'] as num).toInt(),
      total: (j['total'] as num).toInt(),
    );

  Map<String, dynamic> toJson() => {
      'page': page,
      'page_size': pageSize,
      'total': total,
      };
}

class PhoneCandidatesResponse {
  const PhoneCandidatesResponse({
    required this.data,
  });

  final List<PhoneCandidatesResponseDataItem> data;

  factory PhoneCandidatesResponse.fromJson(Map<String, dynamic> j) => PhoneCandidatesResponse(
      data: (j['data'] as List).map((e) => PhoneCandidatesResponseDataItem.fromJson(e as Map<String, dynamic>)).toList(),
    );

  Map<String, dynamic> toJson() => {
      'data': data.map((e) => e.toJson()).toList(),
      };
}

class PhoneCandidatesResponseDataItem {
  const PhoneCandidatesResponseDataItem({
    required this.candidateId,
    required this.company,
    required this.customerName,
    required this.customerNoMasked,
  });

  /// Token kandidat
  final String candidateId;
  final CompanyRef company;
  final String customerName;
  final String customerNoMasked;

  factory PhoneCandidatesResponseDataItem.fromJson(Map<String, dynamic> j) => PhoneCandidatesResponseDataItem(
      candidateId: j['candidate_id'] as String,
      company: CompanyRef.fromJson(j['company'] as Map<String, dynamic>),
      customerName: j['customer_name'] as String,
      customerNoMasked: j['customer_no_masked'] as String,
    );

  Map<String, dynamic> toJson() => {
      'candidate_id': candidateId,
      'company': company.toJson(),
      'customer_name': customerName,
      'customer_no_masked': customerNoMasked,
      };
}

/// Rincian Phase 1 §B7 / A-04 "Perhitungan poin"
class PointCalculation {
  const PointCalculation({
    required this.grossAmount,
    required this.lineDiscountAmount,
    required this.headerDiscountAlloc,
    this.taxExcludedAmount,
    this.eligibleBeforeReturns,
    this.returnedAmount,
    required this.eligibleAmount,
    required this.rupiahPerPoint,
    required this.targetPoints,
    required this.rounding,
  });

  final String grossAmount;
  final String lineDiscountAmount;
  /// "Porsi diskon faktur"
  final String headerDiscountAlloc;
  /// Dari dokumen (TD-28)
  final String? taxExcludedAmount;
  /// Nilai dihitung sebelum retur
  final String? eligibleBeforeReturns;
  final String? returnedAmount;
  /// "Nilai dihitung"
  final String eligibleAmount;
  /// Rupiah per 1 poin, mis. "5000000.00"; "0" bila belum dihitung
  final String rupiahPerPoint;
  final int targetPoints;
  /// Tabungan member (V1-6): target_points = bagian faktur ini dari floor(jumlah nilai / Rupiah per poin)
  final PointCalculationRounding rounding;

  factory PointCalculation.fromJson(Map<String, dynamic> j) => PointCalculation(
      grossAmount: j['gross_amount'] as String,
      lineDiscountAmount: j['line_discount_amount'] as String,
      headerDiscountAlloc: j['header_discount_alloc'] as String,
      taxExcludedAmount: j['tax_excluded_amount'] == null ? null : j['tax_excluded_amount'] as String,
      eligibleBeforeReturns: j['eligible_before_returns'] == null ? null : j['eligible_before_returns'] as String,
      returnedAmount: j['returned_amount'] == null ? null : j['returned_amount'] as String,
      eligibleAmount: j['eligible_amount'] as String,
      rupiahPerPoint: j['rupiah_per_point'] as String,
      targetPoints: (j['target_points'] as num).toInt(),
      rounding: PointCalculationRounding.fromJson(j['rounding'] as String),
    );

  Map<String, dynamic> toJson() => {
      'gross_amount': grossAmount,
      'line_discount_amount': lineDiscountAmount,
      'header_discount_alloc': headerDiscountAlloc,
      if (taxExcludedAmount != null) 'tax_excluded_amount': taxExcludedAmount!,
      if (eligibleBeforeReturns != null) 'eligible_before_returns': eligibleBeforeReturns!,
      if (returnedAmount != null) 'returned_amount': returnedAmount!,
      'eligible_amount': eligibleAmount,
      'rupiah_per_point': rupiahPerPoint,
      'target_points': targetPoints,
      'rounding': rounding.json,
      };
}

class PointHistoryResponse {
  const PointHistoryResponse({
    required this.data,
    required this.meta,
  });

  final List<MemberLedgerEntry> data;
  final CursorMeta meta;

  factory PointHistoryResponse.fromJson(Map<String, dynamic> j) => PointHistoryResponse(
      data: (j['data'] as List).map((e) => MemberLedgerEntry.fromJson(e as Map<String, dynamic>)).toList(),
      meta: CursorMeta.fromJson(j['meta'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'data': data.map((e) => e.toJson()).toList(),
      'meta': meta.toJson(),
      };
}

class PointSummary {
  const PointSummary({
    required this.available,
    required this.pending,
    required this.onHold,
    required this.pointDebt,
    required this.expiringSoon,
    required this.lifetimeEarned,
    required this.lifetimeRedeemed,
    required this.canRedeem,
    this.redeemBlockedReason,
    this.savings,
    required this.dataAsOf,
  });

  final int available;
  final int pending;
  /// Bagian dari pending yang "Ditahan sementara" (RDB-5)
  final int onHold;
  /// Koreksi tertunda (OBD-13)
  final int pointDebt;
  final List<PointSummaryExpiringSoonItem> expiringSoon;
  final int lifetimeEarned;
  final int lifetimeRedeemed;
  final bool canRedeem;
  final PointSummaryRedeemBlockedReason? redeemBlockedReason;
  /// Tabungan menuju poin berikutnya (V1-8, dokumen 48). null bila belum ada program atau aturan aktif.
  final PointSummarySavings? savings;
  /// "Diperbarui 10.42" saat offline (CL-1)
  final DateTime dataAsOf;

  factory PointSummary.fromJson(Map<String, dynamic> j) => PointSummary(
      available: (j['available'] as num).toInt(),
      pending: (j['pending'] as num).toInt(),
      onHold: (j['on_hold'] as num).toInt(),
      pointDebt: (j['point_debt'] as num).toInt(),
      expiringSoon: (j['expiring_soon'] as List).map((e) => PointSummaryExpiringSoonItem.fromJson(e as Map<String, dynamic>)).toList(),
      lifetimeEarned: (j['lifetime_earned'] as num).toInt(),
      lifetimeRedeemed: (j['lifetime_redeemed'] as num).toInt(),
      canRedeem: j['can_redeem'] as bool,
      redeemBlockedReason: j['redeem_blocked_reason'] == null ? null : PointSummaryRedeemBlockedReason.fromJson(j['redeem_blocked_reason'] as String),
      savings: j['savings'] == null ? null : PointSummarySavings.fromJson(j['savings'] as Map<String, dynamic>),
      dataAsOf: DateTime.parse(j['data_as_of'] as String),
    );

  Map<String, dynamic> toJson() => {
      'available': available,
      'pending': pending,
      'on_hold': onHold,
      'point_debt': pointDebt,
      'expiring_soon': expiringSoon.map((e) => e.toJson()).toList(),
      'lifetime_earned': lifetimeEarned,
      'lifetime_redeemed': lifetimeRedeemed,
      'can_redeem': canRedeem,
      if (redeemBlockedReason != null) 'redeem_blocked_reason': redeemBlockedReason!.json,
      if (savings != null) 'savings': savings!.toJson(),
      'data_as_of': dataAsOf.toUtc().toIso8601String(),
      };
}

class PointSummaryExpiringSoonItem {
  const PointSummaryExpiringSoonItem({
    required this.points,
    required this.expiresAt,
  });

  final int points;
  final DateTime expiresAt;

  factory PointSummaryExpiringSoonItem.fromJson(Map<String, dynamic> j) => PointSummaryExpiringSoonItem(
      points: (j['points'] as num).toInt(),
      expiresAt: DateTime.parse(j['expires_at'] as String),
    );

  Map<String, dynamic> toJson() => {
      'points': points,
      'expires_at': expiresAt.toUtc().toIso8601String(),
      };
}

/// Tabungan menuju poin berikutnya (V1-8, dokumen 48). null bila belum ada program atau aturan aktif.
class PointSummarySavings {
  const PointSummarySavings({
    required this.towardNext,
    required this.rupiahPerPoint,
  });

  /// Rupiah yang sudah terkumpul menuju poin berikutnya
  final String towardNext;
  /// Rupiah per 1 poin yang berlaku hari ini
  final String rupiahPerPoint;

  factory PointSummarySavings.fromJson(Map<String, dynamic> j) => PointSummarySavings(
      towardNext: j['toward_next'] as String,
      rupiahPerPoint: j['rupiah_per_point'] as String,
    );

  Map<String, dynamic> toJson() => {
      'toward_next': towardNext,
      'rupiah_per_point': rupiahPerPoint,
      };
}

class PublicGetSupportResponse {
  const PublicGetSupportResponse({
    required this.data,
  });

  final MemberSupport data;

  factory PublicGetSupportResponse.fromJson(Map<String, dynamic> j) => PublicGetSupportResponse(
      data: MemberSupport.fromJson(j['data'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'data': data.toJson(),
      };
}

class RedeemRequest {
  const RedeemRequest({
    required this.rewardId,
    required this.expectedPoints,
    this.shippingAddress,
  });

  final String rewardId;
  final int expectedPoints;
  final ShippingAddress? shippingAddress;

  factory RedeemRequest.fromJson(Map<String, dynamic> j) => RedeemRequest(
      rewardId: j['reward_id'] as String,
      expectedPoints: (j['expected_points'] as num).toInt(),
      shippingAddress: j['shipping_address'] == null ? null : ShippingAddress.fromJson(j['shipping_address'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'reward_id': rewardId,
      'expected_points': expectedPoints,
      if (shippingAddress != null) 'shipping_address': shippingAddress!.toJson(),
      };
}

class RedeemResponse {
  const RedeemResponse({
    required this.data,
  });

  final MemberRedemption data;

  factory RedeemResponse.fromJson(Map<String, dynamic> j) => RedeemResponse(
      data: MemberRedemption.fromJson(j['data'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'data': data.toJson(),
      };
}

class RefreshRequest {
  const RefreshRequest({
    required this.refreshToken,
    required this.deviceId,
  });

  final String refreshToken;
  final String deviceId;

  static const deviceIdMaxLength = 200;

  factory RefreshRequest.fromJson(Map<String, dynamic> j) => RefreshRequest(
      refreshToken: j['refresh_token'] as String,
      deviceId: j['device_id'] as String,
    );

  Map<String, dynamic> toJson() => {
      'refresh_token': refreshToken,
      'device_id': deviceId,
      };
}

class RefreshResponse {
  const RefreshResponse({
    required this.data,
  });

  final TokenPair data;

  factory RefreshResponse.fromJson(Map<String, dynamic> j) => RefreshResponse(
      data: TokenPair.fromJson(j['data'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'data': data.toJson(),
      };
}

class RegisterRequest {
  const RegisterRequest({
    required this.otpToken,
    required this.device,
    required this.name,
    required this.password,
    this.companyName,
    this.address,
    required this.consents,
  });

  final String otpToken;
  final DeviceInfo device;
  final String name;
  final String password;
  /// Nama usaha/toko (opsional)
  final String? companyName;
  /// Wajib di aplikasi; server menerima null untuk klien lama
  final String? address;
  final RegisterRequestConsents consents;

  static const nameMinLength = 2;
  static const nameMaxLength = 120;
  static const passwordMinLength = 8;
  static const passwordMaxLength = 200;
  static const companyNameMaxLength = 200;
  static const addressMaxLength = 500;

  factory RegisterRequest.fromJson(Map<String, dynamic> j) => RegisterRequest(
      otpToken: j['otp_token'] as String,
      device: DeviceInfo.fromJson(j['device'] as Map<String, dynamic>),
      name: j['name'] as String,
      password: j['password'] as String,
      companyName: j['company_name'] == null ? null : j['company_name'] as String,
      address: j['address'] == null ? null : j['address'] as String,
      consents: RegisterRequestConsents.fromJson(j['consents'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'otp_token': otpToken,
      'device': device.toJson(),
      'name': name,
      'password': password,
      if (companyName != null) 'company_name': companyName!,
      if (address != null) 'address': address!,
      'consents': consents.toJson(),
      };
}

class RegisterRequestConsents {
  const RegisterRequestConsents({
    required this.tncVersion,
    required this.privacyVersion,
    this.marketingOptIn,
  });

  final String tncVersion;
  final String privacyVersion;
  /// RN-2
  final bool? marketingOptIn;

  factory RegisterRequestConsents.fromJson(Map<String, dynamic> j) => RegisterRequestConsents(
      tncVersion: j['tnc_version'] as String,
      privacyVersion: j['privacy_version'] as String,
      marketingOptIn: j['marketing_opt_in'] == null ? null : j['marketing_opt_in'] as bool,
    );

  Map<String, dynamic> toJson() => {
      'tnc_version': tncVersion,
      'privacy_version': privacyVersion,
      if (marketingOptIn != null) 'marketing_opt_in': marketingOptIn!,
      };
}

class RegisterResponse {
  const RegisterResponse({
    required this.data,
  });

  final MemberSession data;

  factory RegisterResponse.fromJson(Map<String, dynamic> j) => RegisterResponse(
      data: MemberSession.fromJson(j['data'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'data': data.toJson(),
      };
}

class ResetPasswordRequest {
  const ResetPasswordRequest({
    required this.otpToken,
    required this.password,
    required this.device,
  });

  final String otpToken;
  final String password;
  final DeviceInfo device;

  static const passwordMinLength = 8;
  static const passwordMaxLength = 200;

  factory ResetPasswordRequest.fromJson(Map<String, dynamic> j) => ResetPasswordRequest(
      otpToken: j['otp_token'] as String,
      password: j['password'] as String,
      device: DeviceInfo.fromJson(j['device'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'otp_token': otpToken,
      'password': password,
      'device': device.toJson(),
      };
}

class ResetPasswordResponse {
  const ResetPasswordResponse({
    required this.data,
  });

  final MemberSession data;

  factory ResetPasswordResponse.fromJson(Map<String, dynamic> j) => ResetPasswordResponse(
      data: MemberSession.fromJson(j['data'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'data': data.toJson(),
      };
}

class RewardCategoriesResponse {
  const RewardCategoriesResponse({
    required this.data,
  });

  final List<RewardCategoriesResponseDataItem> data;

  factory RewardCategoriesResponse.fromJson(Map<String, dynamic> j) => RewardCategoriesResponse(
      data: (j['data'] as List).map((e) => RewardCategoriesResponseDataItem.fromJson(e as Map<String, dynamic>)).toList(),
    );

  Map<String, dynamic> toJson() => {
      'data': data.map((e) => e.toJson()).toList(),
      };
}

class RewardCategoriesResponseDataItem {
  const RewardCategoriesResponseDataItem({
    required this.id,
    required this.name,
  });

  final String id;
  final String name;

  factory RewardCategoriesResponseDataItem.fromJson(Map<String, dynamic> j) => RewardCategoriesResponseDataItem(
      id: j['id'] as String,
      name: j['name'] as String,
    );

  Map<String, dynamic> toJson() => {
      'id': id,
      'name': name,
      };
}

class SendOtpRequest {
  const SendOtpRequest({
    required this.phoneE164,
    required this.purpose,
    this.channel,
  });

  final String phoneE164;
  /// AP-1: AUTH menggantikan REGISTER/LOGIN (RG-6)
  final SendOtpRequestPurpose purpose;
  /// PRIMARY = saluran utama penyedia OTP (OBD-20). SMS = "Kirim lewat SMS" (RG-3 terbuka).
  final SendOtpRequestChannel? channel;

  factory SendOtpRequest.fromJson(Map<String, dynamic> j) => SendOtpRequest(
      phoneE164: j['phone_e164'] as String,
      purpose: SendOtpRequestPurpose.fromJson(j['purpose'] as String),
      channel: j['channel'] == null ? null : SendOtpRequestChannel.fromJson(j['channel'] as String),
    );

  Map<String, dynamic> toJson() => {
      'phone_e164': phoneE164,
      'purpose': purpose.json,
      if (channel != null) 'channel': channel!.json,
      };
}

class SendOtpResponse {
  const SendOtpResponse({
    required this.data,
  });

  final SendOtpResponseData data;

  factory SendOtpResponse.fromJson(Map<String, dynamic> j) => SendOtpResponse(
      data: SendOtpResponseData.fromJson(j['data'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'data': data.toJson(),
      };
}

class SendOtpResponseData {
  const SendOtpResponseData({
    required this.otpRequestId,
    required this.expiresAt,
    required this.resendAvailableAt,
  });

  final String otpRequestId;
  final DateTime expiresAt;
  final DateTime resendAvailableAt;

  factory SendOtpResponseData.fromJson(Map<String, dynamic> j) => SendOtpResponseData(
      otpRequestId: j['otp_request_id'] as String,
      expiresAt: DateTime.parse(j['expires_at'] as String),
      resendAvailableAt: DateTime.parse(j['resend_available_at'] as String),
    );

  Map<String, dynamic> toJson() => {
      'otp_request_id': otpRequestId,
      'expires_at': expiresAt.toUtc().toIso8601String(),
      'resend_available_at': resendAvailableAt.toUtc().toIso8601String(),
      };
}

class SetNotificationPreferencesResponse {
  const SetNotificationPreferencesResponse({
    required this.data,
  });

  final NotificationPreferences data;

  factory SetNotificationPreferencesResponse.fromJson(Map<String, dynamic> j) => SetNotificationPreferencesResponse(
      data: NotificationPreferences.fromJson(j['data'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'data': data.toJson(),
      };
}

class SetPushTokenRequest {
  const SetPushTokenRequest({
    required this.fcmToken,
  });

  /// null = izin pemberitahuan dimatikan di HP
  final String? fcmToken;

  factory SetPushTokenRequest.fromJson(Map<String, dynamic> j) => SetPushTokenRequest(
      fcmToken: j['fcm_token'] == null ? null : j['fcm_token'] as String,
    );

  Map<String, dynamic> toJson() => {
      'fcm_token': fcmToken == null ? null : fcmToken!,
      };
}

class ShippingAddress {
  const ShippingAddress({
    required this.recipientName,
    required this.phoneE164,
    required this.addressLine,
    this.notes,
  });

  final String recipientName;
  final String phoneE164;
  final String addressLine;
  final String? notes;

  static const recipientNameMinLength = 2;
  static const recipientNameMaxLength = 120;
  static const addressLineMinLength = 5;
  static const addressLineMaxLength = 500;
  static const notesMaxLength = 200;

  factory ShippingAddress.fromJson(Map<String, dynamic> j) => ShippingAddress(
      recipientName: j['recipient_name'] as String,
      phoneE164: j['phone_e164'] as String,
      addressLine: j['address_line'] as String,
      notes: j['notes'] == null ? null : j['notes'] as String,
    );

  Map<String, dynamic> toJson() => {
      'recipient_name': recipientName,
      'phone_e164': phoneE164,
      'address_line': addressLine,
      if (notes != null) 'notes': notes!,
      };
}

class SubmitLinkDocumentsRequest {
  const SubmitLinkDocumentsRequest({
    required this.uploadIds,
    this.note,
  });

  final List<String> uploadIds;
  final String? note;

  static const uploadIdsMinItems = 1;
  static const uploadIdsMaxItems = 3;
  static const noteMaxLength = 500;

  factory SubmitLinkDocumentsRequest.fromJson(Map<String, dynamic> j) => SubmitLinkDocumentsRequest(
      uploadIds: (j['upload_ids'] as List).map((e) => e as String).toList(),
      note: j['note'] == null ? null : j['note'] as String,
    );

  Map<String, dynamic> toJson() => {
      'upload_ids': uploadIds.map((e) => e).toList(),
      if (note != null) 'note': note!,
      };
}

class SubmitLinkDocumentsResponse {
  const SubmitLinkDocumentsResponse({
    required this.data,
  });

  final MemberCustomerLink data;

  factory SubmitLinkDocumentsResponse.fromJson(Map<String, dynamic> j) => SubmitLinkDocumentsResponse(
      data: MemberCustomerLink.fromJson(j['data'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'data': data.toJson(),
      };
}

class TokenPair {
  const TokenPair({
    required this.accessToken,
    required this.accessTokenExpiresAt,
    required this.refreshToken,
  });

  final String accessToken;
  final DateTime accessTokenExpiresAt;
  final String refreshToken;

  factory TokenPair.fromJson(Map<String, dynamic> j) => TokenPair(
      accessToken: j['access_token'] as String,
      accessTokenExpiresAt: DateTime.parse(j['access_token_expires_at'] as String),
      refreshToken: j['refresh_token'] as String,
    );

  Map<String, dynamic> toJson() => {
      'access_token': accessToken,
      'access_token_expires_at': accessTokenExpiresAt.toUtc().toIso8601String(),
      'refresh_token': refreshToken,
      };
}

class TransactionPointsSummaryResponse {
  const TransactionPointsSummaryResponse({
    required this.data,
  });

  final List<TransactionPointsSummaryResponseDataItem> data;

  factory TransactionPointsSummaryResponse.fromJson(Map<String, dynamic> j) => TransactionPointsSummaryResponse(
      data: (j['data'] as List).map((e) => TransactionPointsSummaryResponseDataItem.fromJson(e as Map<String, dynamic>)).toList(),
    );

  Map<String, dynamic> toJson() => {
      'data': data.map((e) => e.toJson()).toList(),
      };
}

class TransactionPointsSummaryResponseDataItem {
  const TransactionPointsSummaryResponseDataItem({
    required this.status,
    required this.transactions,
    required this.points,
  });

  final MemberTransactionStatus status;
  final int transactions;
  final int points;

  static const transactionsMinimum = 0;

  factory TransactionPointsSummaryResponseDataItem.fromJson(Map<String, dynamic> j) => TransactionPointsSummaryResponseDataItem(
      status: MemberTransactionStatus.fromJson(j['status'] as String),
      transactions: (j['transactions'] as num).toInt(),
      points: (j['points'] as num).toInt(),
    );

  Map<String, dynamic> toJson() => {
      'status': status.json,
      'transactions': transactions,
      'points': points,
      };
}

class UploadTicket {
  const UploadTicket({
    required this.uploadId,
    required this.uploadUrl,
    required this.method,
    this.headers,
    required this.expiresAt,
  });

  final String uploadId;
  final String uploadUrl;
  final UploadTicketMethod method;
  final Map<String, String>? headers;
  final DateTime expiresAt;

  factory UploadTicket.fromJson(Map<String, dynamic> j) => UploadTicket(
      uploadId: j['upload_id'] as String,
      uploadUrl: j['upload_url'] as String,
      method: UploadTicketMethod.fromJson(j['method'] as String),
      headers: j['headers'] == null ? null : (j['headers'] as Map).map((k, e) => MapEntry(k as String, e as String)),
      expiresAt: DateTime.parse(j['expires_at'] as String),
    );

  Map<String, dynamic> toJson() => {
      'upload_id': uploadId,
      'upload_url': uploadUrl,
      'method': method.json,
      if (headers != null) 'headers': headers!,
      'expires_at': expiresAt.toUtc().toIso8601String(),
      };
}

class VerifyOtpRequest {
  const VerifyOtpRequest({
    required this.otpRequestId,
    required this.code,
  });

  final String otpRequestId;
  final String code;

  factory VerifyOtpRequest.fromJson(Map<String, dynamic> j) => VerifyOtpRequest(
      otpRequestId: j['otp_request_id'] as String,
      code: j['code'] as String,
    );

  Map<String, dynamic> toJson() => {
      'otp_request_id': otpRequestId,
      'code': code,
      };
}

class VerifyOtpResponse {
  const VerifyOtpResponse({
    required this.data,
  });

  final VerifyOtpResponseData data;

  factory VerifyOtpResponse.fromJson(Map<String, dynamic> j) => VerifyOtpResponse(
      data: VerifyOtpResponseData.fromJson(j['data'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'data': data.toJson(),
      };
}

class VerifyOtpResponseData {
  const VerifyOtpResponseData({
    required this.otpToken,
    required this.otpTokenExpiresAt,
    required this.accountState,
  });

  /// Token sekali pakai untuk register/login/aksi sensitif
  final String otpToken;
  final DateTime otpTokenExpiresAt;
  final VerifyOtpResponseDataAccountState accountState;

  factory VerifyOtpResponseData.fromJson(Map<String, dynamic> j) => VerifyOtpResponseData(
      otpToken: j['otp_token'] as String,
      otpTokenExpiresAt: DateTime.parse(j['otp_token_expires_at'] as String),
      accountState: VerifyOtpResponseDataAccountState.fromJson(j['account_state'] as String),
    );

  Map<String, dynamic> toJson() => {
      'otp_token': otpToken,
      'otp_token_expires_at': otpTokenExpiresAt.toUtc().toIso8601String(),
      'account_state': accountState.json,
      };
}

