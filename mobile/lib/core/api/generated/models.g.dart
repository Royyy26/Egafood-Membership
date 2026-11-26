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
  /// Nilai yang belum dikenal aplikasi versi ini.
  unknown('');

  const MemberLedgerEntryEntryType(this.json);
  final String json;

  static MemberLedgerEntryEntryType fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);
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

enum MembershipCategory {
  distributor('DISTRIBUTOR'),
  agent('AGENT'),
  customer('CUSTOMER'),
  /// Nilai yang belum dikenal aplikasi versi ini.
  unknown('');

  const MembershipCategory(this.json);
  final String json;

  static MembershipCategory fromJson(String v) => values.firstWhere((e) => e.json == v, orElse: () => unknown);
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

class LinkByCustomerNoRequest {
  const LinkByCustomerNoRequest({
    required this.customerNo,
    this.databaseId,
  });

  final String customerNo;
  final String? databaseId;

  static const customerNoMinLength = 1;
  static const customerNoMaxLength = 60;

  factory LinkByCustomerNoRequest.fromJson(Map<String, dynamic> j) => LinkByCustomerNoRequest(
      customerNo: j['customer_no'] as String,
      databaseId: j['database_id'] == null ? null : j['database_id'] as String,
    );

  Map<String, dynamic> toJson() => {
      'customer_no': customerNo,
      if (databaseId != null) 'database_id': databaseId!,
      };
}

class LinkByCustomerNoResponse {
  const LinkByCustomerNoResponse({
    required this.data,
  });

  final LinkResult data;

  factory LinkByCustomerNoResponse.fromJson(Map<String, dynamic> j) => LinkByCustomerNoResponse(
      data: LinkResult.fromJson(j['data'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'data': data.toJson(),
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

class ListCompaniesResponse {
  const ListCompaniesResponse({
    required this.data,
  });

  final List<CompanyRef> data;

  factory ListCompaniesResponse.fromJson(Map<String, dynamic> j) => ListCompaniesResponse(
      data: (j['data'] as List).map((e) => CompanyRef.fromJson(e as Map<String, dynamic>)).toList(),
    );

  Map<String, dynamic> toJson() => {
      'data': data.map((e) => e.toJson()).toList(),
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

class LoginRequest {
  const LoginRequest({
    required this.otpToken,
    required this.device,
  });

  final String otpToken;
  final DeviceInfo device;

  factory LoginRequest.fromJson(Map<String, dynamic> j) => LoginRequest(
      otpToken: j['otp_token'] as String,
      device: DeviceInfo.fromJson(j['device'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'otp_token': otpToken,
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

class ManualLinkRequestRequest {
  const ManualLinkRequestRequest({
    required this.databaseId,
    this.customerNo,
    this.note,
    required this.uploadIds,
  });

  final String databaseId;
  final String? customerNo;
  final String? note;
  final List<String> uploadIds;

  static const customerNoMaxLength = 60;
  static const noteMaxLength = 500;
  static const uploadIdsMinItems = 1;
  static const uploadIdsMaxItems = 3;

  factory ManualLinkRequestRequest.fromJson(Map<String, dynamic> j) => ManualLinkRequestRequest(
      databaseId: j['database_id'] as String,
      customerNo: j['customer_no'] == null ? null : j['customer_no'] as String,
      note: j['note'] == null ? null : j['note'] as String,
      uploadIds: (j['upload_ids'] as List).map((e) => e as String).toList(),
    );

  Map<String, dynamic> toJson() => {
      'database_id': databaseId,
      if (customerNo != null) 'customer_no': customerNo!,
      if (note != null) 'note': note!,
      'upload_ids': uploadIds.map((e) => e).toList(),
      };
}

class ManualLinkRequestResponse {
  const ManualLinkRequestResponse({
    required this.data,
  });

  final MemberCustomerLink data;

  factory ManualLinkRequestResponse.fromJson(Map<String, dynamic> j) => ManualLinkRequestResponse(
      data: MemberCustomerLink.fromJson(j['data'] as Map<String, dynamic>),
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

class MemberProfile {
  const MemberProfile({
    required this.id,
    required this.membershipNumber,
    required this.name,
    required this.phoneMasked,
    this.email,
    required this.category,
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
  final MembershipCategory category;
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
      category: MembershipCategory.fromJson(j['category'] as String),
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
      'category': category.json,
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
    required this.category,
    this.companyName,
    this.picName,
    this.address,
    this.distributionArea,
    this.distributorNameText,
    required this.consents,
  });

  final String otpToken;
  final DeviceInfo device;
  final String name;
  final MembershipCategory category;
  final String? companyName;
  final String? picName;
  final String? address;
  final String? distributionArea;
  /// Untuk Agen; diisi bebas lalu direview admin (OBD-07)
  final String? distributorNameText;
  final RegisterRequestConsents consents;

  static const nameMinLength = 2;
  static const nameMaxLength = 120;
  static const companyNameMaxLength = 200;
  static const picNameMaxLength = 120;
  static const addressMaxLength = 500;
  static const distributionAreaMaxLength = 200;
  static const distributorNameTextMaxLength = 200;

  factory RegisterRequest.fromJson(Map<String, dynamic> j) => RegisterRequest(
      otpToken: j['otp_token'] as String,
      device: DeviceInfo.fromJson(j['device'] as Map<String, dynamic>),
      name: j['name'] as String,
      category: MembershipCategory.fromJson(j['category'] as String),
      companyName: j['company_name'] == null ? null : j['company_name'] as String,
      picName: j['pic_name'] == null ? null : j['pic_name'] as String,
      address: j['address'] == null ? null : j['address'] as String,
      distributionArea: j['distribution_area'] == null ? null : j['distribution_area'] as String,
      distributorNameText: j['distributor_name_text'] == null ? null : j['distributor_name_text'] as String,
      consents: RegisterRequestConsents.fromJson(j['consents'] as Map<String, dynamic>),
    );

  Map<String, dynamic> toJson() => {
      'otp_token': otpToken,
      'device': device.toJson(),
      'name': name,
      'category': category.json,
      if (companyName != null) 'company_name': companyName!,
      if (picName != null) 'pic_name': picName!,
      if (address != null) 'address': address!,
      if (distributionArea != null) 'distribution_area': distributionArea!,
      if (distributorNameText != null) 'distributor_name_text': distributorNameText!,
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

