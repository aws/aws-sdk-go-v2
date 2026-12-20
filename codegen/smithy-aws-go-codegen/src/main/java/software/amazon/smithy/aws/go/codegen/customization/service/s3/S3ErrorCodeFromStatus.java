package software.amazon.smithy.aws.go.codegen.customization.service.s3;

import java.util.List;
import software.amazon.smithy.aws.go.codegen.customization.AwsCustomGoDependency;
import software.amazon.smithy.go.codegen.SymbolUtils;
import software.amazon.smithy.go.codegen.integration.GoIntegration;
import software.amazon.smithy.go.codegen.integration.MiddlewareRegistrar;
import software.amazon.smithy.go.codegen.integration.RuntimeClientPlugin;

/**
 * S3 error responses can have no usable body (HEAD requests never have one, and some proxies and gateways return HTML
 * or nothing), in which case the error code and message are derived from the HTTP status code, e.g. NotFound for a
 * 404. This is what makes types.NotFound match for HeadObject and HeadBucket.
 * <p>
 * Schema serde protocols have no S3-specific error handling, so the customization gives them an error body to work
 * with.
 */
public class S3ErrorCodeFromStatus implements GoIntegration {
    private static final String ADD_ERROR_HANDLER_INTERNAL = "HandleErrorResponseWithoutCode";

    @Override
    public byte getOrder() {
        // The associated customization ordering is relative to operation deserializers
        // and thus the integration should be added at the end.
        return 127;
    }

    @Override
    public List<RuntimeClientPlugin> getClientPlugins() {
        return List.of(
                RuntimeClientPlugin.builder()
                        .servicePredicate(S3ModelUtils::isServiceS3)
                        .registerMiddleware(MiddlewareRegistrar.builder()
                                .resolvedFunction(SymbolUtils.createValueSymbolBuilder(ADD_ERROR_HANDLER_INTERNAL,
                                        AwsCustomGoDependency.S3_CUSTOMIZATION).build())
                                .build())
                        .build()
        );
    }
}
