// Unggah foto bukti (M-07c, M-09b): tiap foto diunggah begitu dipilih (tiket POST /uploads/mapping-evidence lalu PUT
// ke URL bertanda tangan), sehingga kirim hanya membawa upload_ids. Jenis dan ukuran diperiksa dulu di aplikasi;
// backend tetap memeriksa. Batas dari kontrak (CreateEvidenceUploadRequest, *.uploadIdsMaxItems).
import 'dart:typed_data';

import 'package:dio/dio.dart';
import 'package:flutter/foundation.dart' show kIsWeb;
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:image_picker/image_picker.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api/api_error.dart';
import '../../core/api/generated/models.g.dart';
import '../../core/config.dart';
import '../../core/session.dart';
import '../../design/theme.dart';
import '../../design/widgets.dart';

enum UpState { uploading, done, failed }

enum UpFail { tooBig, badType, network, server }

class UpItem {
  UpItem(this.bytes, this.contentType);
  final Uint8List bytes;
  final CreateEvidenceUploadRequestContentType? contentType;
  UpState state = UpState.uploading;
  double progress = 0;
  String? uploadId;
  UpFail? fail;
  final cancel = CancelToken();
}

final _maxMb = (CreateEvidenceUploadRequest.sizeBytesMaximum / (1024 * 1024)).floor();
String get evidenceRulesHint => 'JPG, PNG, atau WebP · maksimal $_maxMb MB per foto';

/// Jenis gambar dari tanda tangan berkas (bukan dari nama berkas).
CreateEvidenceUploadRequestContentType? sniffImage(Uint8List b) {
  if (b.length >= 3 && b[0] == 0xFF && b[1] == 0xD8 && b[2] == 0xFF) return CreateEvidenceUploadRequestContentType.imageJpeg;
  if (b.length >= 8 && b[0] == 0x89 && b[1] == 0x50 && b[2] == 0x4E && b[3] == 0x47) {
    return CreateEvidenceUploadRequestContentType.imagePng;
  }
  if (b.length >= 12 &&
      String.fromCharCodes(b.sublist(0, 4)) == 'RIFF' &&
      String.fromCharCodes(b.sublist(8, 12)) == 'WEBP') {
    return CreateEvidenceUploadRequestContentType.imageWebp;
  }
  return null;
}

class EvidenceUploads extends ChangeNotifier {
  EvidenceUploads(this.ref, {required this.max});
  final WidgetRef ref;
  final int max;
  final items = <UpItem>[];
  bool _disposed = false;

  bool get busy => items.any((i) => i.state == UpState.uploading);
  bool get hasFailed => items.any((i) => i.state == UpState.failed);
  List<String> get ids => [for (final i in items) if (i.uploadId != null) i.uploadId!];
  bool get ready => items.isNotEmpty && !busy && !hasFailed;
  bool get full => items.length >= max;

  void _notify() {
    if (!_disposed) notifyListeners();
  }

  @override
  void dispose() {
    _disposed = true;
    for (final i in items) {
      i.cancel.cancel();
    }
    super.dispose();
  }

  Future<void> pick(ImageSource source) async {
    if (full) return;
    final x = await ImagePicker().pickImage(source: source);
    if (x == null) return;
    final bytes = await x.readAsBytes();
    final it = UpItem(bytes, sniffImage(bytes));
    items.add(it);
    if (it.contentType == null) {
      _failed(it, UpFail.badType);
    } else if (bytes.length > CreateEvidenceUploadRequest.sizeBytesMaximum || bytes.isEmpty) {
      _failed(it, UpFail.tooBig);
    } else {
      _notify();
      await _upload(it);
    }
  }

  void _failed(UpItem it, UpFail f) {
    it
      ..state = UpState.failed
      ..fail = f;
    _notify();
  }

  Future<void> _upload(UpItem it) async {
    try {
      final t = await ref.read(memberApiProvider).createEvidenceUpload(
          CreateEvidenceUploadRequest(contentType: it.contentType!, sizeBytes: it.bytes.length),
          cancelToken: it.cancel);
      final headers = <String, String>{...?t.data.headers};
      if (!kIsWeb) headers[Headers.contentLengthHeader] = '${it.bytes.length}';
      await Dio().request<void>(
        AppConfig.uploadUrl(t.data.uploadUrl),
        data: Stream<List<int>>.value(it.bytes),
        options: Options(method: t.data.method.json, headers: headers),
        cancelToken: it.cancel,
        onSendProgress: (s, total) {
          if (total > 0) {
            it.progress = s / total;
            _notify();
          }
        },
      );
      it
        ..uploadId = t.data.uploadId
        ..state = UpState.done
        ..progress = 1;
      _notify();
    } catch (e) {
      if (it.cancel.isCancelled) return;
      final a = ApiException.from(e);
      _failed(it, a.isNetwork ? UpFail.network : (a.code == ErrorCode.validationFailed ? UpFail.badType : UpFail.server));
    }
  }

  void remove(UpItem it) {
    it.cancel.cancel();
    items.remove(it);
    _notify();
  }

  /// Galat yang ditampilkan di bawah ubin (galat pertama).
  String? get errorText {
    final i = items.indexWhere((x) => x.state == UpState.failed);
    if (i < 0) return null;
    final n = i + 1;
    return switch (items[i].fail!) {
      UpFail.tooBig => 'Foto $n terlalu besar. Hapus, lalu pilih foto lain atau ambil ulang dengan kamera.',
      UpFail.badType => 'Foto $n bukan JPG, PNG, atau WebP. Hapus, lalu pilih foto lain.',
      UpFail.network => 'Foto $n gagal diunggah karena koneksi. Hapus, lalu tambahkan lagi.',
      UpFail.server => 'Foto $n gagal diunggah. Hapus, lalu tambahkan lagi.',
    };
  }
}

/// .upl — deret ubin foto 96×112 dengan tombol hapus, progres unggah, ubin galat, dan "Tambah foto".
class EvidenceTiles extends StatelessWidget {
  const EvidenceTiles({super.key, required this.uploads});
  final EvidenceUploads uploads;

  Future<void> _add(BuildContext context) async {
    final src = await showModalBottomSheet<ImageSource>(
      context: context,
      backgroundColor: EgColors.surface,
      shape: const RoundedRectangleBorder(borderRadius: BorderRadius.vertical(top: Radius.circular(EgRadius.sheet))),
      builder: (c) => SafeArea(
        child: Padding(
          padding: const EdgeInsets.fromLTRB(EgSpace.s4, EgSpace.s5, EgSpace.s4, EgSpace.s3),
          child: Column(mainAxisSize: MainAxisSize.min, crossAxisAlignment: CrossAxisAlignment.stretch, children: [
            Text('Tambah foto', style: EgText.title),
            const SizedBox(height: EgSpace.s3),
            _SheetRow(icon: 'i-plus', label: 'Ambil foto dengan kamera', onTap: () => Navigator.pop(c, ImageSource.camera)),
            _SheetRow(icon: 'i-grid', label: 'Pilih dari galeri', onTap: () => Navigator.pop(c, ImageSource.gallery)),
          ]),
        ),
      ),
    );
    if (src != null) await uploads.pick(src);
  }

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: uploads,
      builder: (context, _) => Wrap(spacing: EgSpace.s3, runSpacing: EgSpace.s3, children: [
        for (var i = 0; i < uploads.items.length; i++) _tile(uploads.items[i], i + 1),
        if (!uploads.full) _addTile(context),
      ]),
    );
  }

  Widget _remove(UpItem it, String label) => Positioned(
        right: -14,
        top: -14,
        child: Semantics(
          button: true,
          label: label,
          child: InkWell(
            customBorder: const CircleBorder(),
            onTap: () => uploads.remove(it),
            child: SizedBox.square(
              dimension: 48,
              child: Center(
                child: Container(
                  width: 26,
                  height: 26,
                  decoration: BoxDecoration(
                      color: EgColors.inverse, shape: BoxShape.circle, border: Border.all(color: EgColors.bg, width: 2)),
                  alignment: Alignment.center,
                  child: const EgIcon('i-x', size: 14, stroke: 2.6, color: Colors.white),
                ),
              ),
            ),
          ),
        ),
      );

  Widget _tile(UpItem it, int n) {
    final Widget body;
    switch (it.state) {
      case UpState.done:
        body = Container(
          clipBehavior: Clip.antiAlias,
          decoration: BoxDecoration(
              borderRadius: BorderRadius.circular(EgRadius.md),
              border: Border.all(color: EgColors.lineStrong),
              boxShadow: EgShadow.e1),
          child: Stack(fit: StackFit.expand, children: [
            Image.memory(it.bytes, fit: BoxFit.cover, gaplessPlayback: true),
            Positioned(
              left: 0,
              right: 0,
              bottom: 0,
              child: Container(
                padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
                color: const Color(0xB82A0F05),
                child: Text('Foto $n', style: inter(500, 12, 16, color: Colors.white)),
              ),
            ),
          ]),
        );
      case UpState.uploading:
        final pct = (it.progress * 100).round();
        body = Semantics(
          liveRegion: true,
          label: 'Foto $n, mengunggah $pct persen',
          child: Container(
            decoration: BoxDecoration(
                color: EgColors.surface,
                borderRadius: BorderRadius.circular(EgRadius.md),
                border: Border.all(color: EgColors.lineStrong)),
            child: Column(mainAxisAlignment: MainAxisAlignment.center, children: [
              SizedBox(
                width: 64,
                child: ClipRRect(
                  borderRadius: BorderRadius.circular(2),
                  child: LinearProgressIndicator(
                      value: it.progress == 0 ? null : it.progress,
                      minHeight: 4,
                      color: EgColors.primary,
                      backgroundColor: EgColors.cr200),
                ),
              ),
              const SizedBox(height: EgSpace.s2),
              Text('Mengunggah $pct%', style: inter(500, 12, 16, color: EgColors.text2).copyWith(fontFeatures: tabular)),
            ]),
          ),
        );
      case UpState.failed:
        final msg = switch (it.fail!) {
          UpFail.tooBig => 'Lebih dari $_maxMb MB',
          UpFail.badType => 'Jenis tidak didukung',
          _ => 'Gagal diunggah',
        };
        body = Semantics(
          liveRegion: true,
          label: 'Foto $n gagal: $msg',
          child: Container(
            padding: const EdgeInsets.symmetric(horizontal: 6),
            decoration: BoxDecoration(
                color: EgColors.errBg, borderRadius: BorderRadius.circular(EgRadius.md), border: Border.all(color: EgColors.err, width: 2)),
            child: Column(mainAxisAlignment: MainAxisAlignment.center, children: [
              const EgIcon('i-alert', size: 22, color: EgColors.err),
              const SizedBox(height: 6),
              Text(msg, textAlign: TextAlign.center, style: inter(600, 12, 16, color: EgExtra.onErrBg)),
            ]),
          ),
        );
    }
    return SizedBox(
      width: 96,
      height: 112,
      child: Stack(clipBehavior: Clip.none, fit: StackFit.expand, children: [
        body,
        _remove(it, it.state == UpState.uploading ? 'Batalkan unggahan foto $n' : 'Hapus foto $n'),
      ]),
    );
  }

  Widget _addTile(BuildContext context) => Semantics(
        button: true,
        label: 'Tambah foto',
        excludeSemantics: true,
        child: InkWell(
          onTap: () => _add(context),
          borderRadius: BorderRadius.circular(EgRadius.md),
          child: CustomPaint(
            painter: _DashedRRect(),
            child: Container(
              width: 96,
              height: 112,
              decoration: BoxDecoration(color: EgColors.surfaceSoft, borderRadius: BorderRadius.circular(EgRadius.md)),
              child: Column(mainAxisAlignment: MainAxisAlignment.center, children: [
                const EgIcon('i-plus', color: EgColors.primary),
                const SizedBox(height: 6),
                Text('Tambah foto', style: inter(600, 12, 16, color: EgColors.primaryInk)),
              ]),
            ),
          ),
        ),
      );
}

class _SheetRow extends StatelessWidget {
  const _SheetRow({required this.icon, required this.label, required this.onTap});
  final String icon;
  final String label;
  final VoidCallback onTap;
  @override
  Widget build(BuildContext context) => InkWell(
        onTap: onTap,
        borderRadius: BorderRadius.circular(EgRadius.md),
        child: SizedBox(
          height: 56,
          child: Row(children: [
            LeadIcon(icon),
            const SizedBox(width: EgSpace.s3),
            Expanded(child: Text(label, style: inter(600, 14, 20, color: EgColors.text))),
          ]),
        ),
      );
}

class _DashedRRect extends CustomPainter {
  @override
  void paint(Canvas canvas, Size s) {
    final path = Path()..addRRect(RRect.fromRectAndRadius(Offset.zero & s, const Radius.circular(EgRadius.md)).deflate(.75));
    final p = Paint()
      ..color = EgColors.cr400
      ..style = PaintingStyle.stroke
      ..strokeWidth = 1.5;
    for (final m in path.computeMetrics()) {
      for (double d = 0; d < m.length; d += 9) {
        canvas.drawPath(m.extractPath(d, d + 5), p);
      }
    }
  }

  @override
  bool shouldRepaint(_) => false;
}
