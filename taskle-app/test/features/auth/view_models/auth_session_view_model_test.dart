import 'package:taskle_app/src/features/auth/view_models/auth_session_view_model.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';

import 'package:taskle_app/src/common/services/connection_service.dart';
import 'package:taskle_app/src/common/services/http_service.dart';
import 'package:taskle_app/src/common/services/storage_service.dart';
import 'package:taskle_app/src/features/auth/repositories/auth_repository.dart';
import 'package:taskle_app/src/features/auth/view_models/login_view_model.dart';
import 'package:taskle_app/src/features/auth/view_models/register_view_model.dart';

class MockConnectionService extends Mock implements ConnectionService {}

class MockHttpService extends Mock implements HttpService {}

class MockStorageService extends Mock implements StorageService {}

class MockAuthRepository extends Mock implements AuthRepository {}

class MockLoginViewModel extends Mock implements LoginViewModel {}

class MockRegisterViewModel extends Mock implements RegisterViewModel {}

class MockAuthSessionViewModel extends Mock implements AuthSessionViewModel {}

void main() {
  late MockAuthRepository mockRepository;
  late AuthSessionViewModelImpl viewModel;

  setUp(() {
    mockRepository = MockAuthRepository();
    viewModel = AuthSessionViewModelImpl(authRepository: mockRepository);
  });

  tearDown(() => viewModel.dispose());

  test('checkSession updates hasSession', () async {
    when(() => mockRepository.hasSession()).thenAnswer((_) async => true);

    await viewModel.checkSession();

    expect(viewModel.state.hasSession, isTrue);
  });

  test('logout clears session', () async {
    when(() => mockRepository.logout()).thenAnswer((_) async {});

    await viewModel.logout();

    expect(viewModel.state.hasSession, isFalse);
  });
}
