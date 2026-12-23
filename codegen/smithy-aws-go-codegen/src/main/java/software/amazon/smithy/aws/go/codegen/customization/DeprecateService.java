package software.amazon.smithy.aws.go.codegen.customization;

import software.amazon.smithy.go.codegen.GoSettings;
import software.amazon.smithy.go.codegen.integration.GoIntegration;
import software.amazon.smithy.model.Model;
import software.amazon.smithy.model.shapes.Shape;
import software.amazon.smithy.model.traits.DeprecatedTrait;
import software.amazon.smithy.model.transform.ModelTransformer;

import java.util.Set;

/**
 * Deprecates an entire service by applying @deprecated to every shape. This will reflect in IDEs and public package
 * documentation.
 */
public class DeprecateService implements GoIntegration {
    private static final String DEPRECATION_MESSAGE =
            "AWS has deprecated this service. It is no longer available for use.";
    private static final Set<String> DEPRECATED = Set.of(
            "com.amazonaws.nimble#nimble",
            "com.amazonaws.iot1clickdevicesservice#IoT1ClickDevicesService",
            "com.amazonaws.iot1clickprojects#AWSIoT1ClickProjects",
            "com.amazonaws.elasticinference#EC2MatterhornCfSoothsayerApiGatewayLambda",
	    "com.amazonaws.privatenetworks#E5GNetworkControllerLambda",
	    "com.amazonaws.opsworks#OpsWorks_20130218",
	    "com.amazonaws.opsworkscm#OpsWorksCM_V2016_11_01",
        "com.amazonaws.sms#AWSServerMigrationService_V2016_10_24",

        // 10/28/25
        "com.amazonaws.qldb#AmazonQLDB",
        "com.amazonaws.qldbsession#QLDBSession",
        "com.amazonaws.robomaker#robomaker",
        "com.amazonaws.lookoutmetrics#LookoutMetrics",
        "com.amazonaws.lookoutvision#LookoutVisionService",
        "com.amazonaws.iotfleethub#AWSIoTFleetHub",
        "com.amazonaws.apptest#AwsApptestControlPlaneService",

        // 11/13/25
        "com.amazonaws.elastictranscoder#EtsCustomerService",

        // 2/9/26
        "com.amazonaws.evidently#Evidently",
        "com.amazonaws.iotanalytics#AWSIoTAnalytics",

        // 6/30/2026
        "com.amazonaws.iotevents#IotColumboService",
        "com.amazonaws.ioteventsdata#IotColumboDataService",
        "com.amazonaws.panorama#OmniCloudServiceLambda",
        "com.amazonaws.simspaceweaver#SimSpaceWeaver",

        // 10/19/2026
        "com.amazonaws.finspace#AWSHabaneroManagementService",
        "com.amazonaws.finspacedata#AWSHabaneroPublicAPI",
        "com.amazonaws.tnb#TNB",

        // 12/23/2026
        "com.amazonaws.proton#AwsProton20200720",
        "com.amazonaws.lookoutequipment#AWSLookoutEquipmentFrontendService"
    );

    @Override
    public Model preprocessModel(Model model, GoSettings settings) {
        var service = settings.getService(model);
        if (!DEPRECATED.contains(service.getId().toString())) {
            return model;
        }

        return ModelTransformer.create().mapShapes(model, shape -> {
            if (shape.isMemberShape()) {
                return shape;
            }

            var deprecated = DeprecatedTrait.builder()
                    .message(DEPRECATION_MESSAGE)
                    .build();
            return Shape.shapeToBuilder(shape)
                    .addTrait(deprecated)
                    .build();
        });
    }
}
