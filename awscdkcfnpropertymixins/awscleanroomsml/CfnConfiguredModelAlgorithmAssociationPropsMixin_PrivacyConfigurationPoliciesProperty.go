package awscleanroomsml


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   privacyConfigurationPoliciesProperty := &PrivacyConfigurationPoliciesProperty{
//   	TrainedModelExports: &TrainedModelExportsConfigurationPolicyProperty{
//   		FilesToExport: &[]*string{
//   			jsii.String("filesToExport"),
//   		},
//   		MaxSize: &TrainedModelExportsMaxSizeProperty{
//   			Unit: jsii.String("unit"),
//   			Value: jsii.Number(123),
//   		},
//   	},
//   	TrainedModelInferenceJobs: &TrainedModelInferenceJobsConfigurationPolicyProperty{
//   		ContainerLogs: &[]interface{}{
//   			&LogsConfigurationPolicyProperty{
//   				AllowedAccountIds: &[]*string{
//   					jsii.String("allowedAccountIds"),
//   				},
//   				FilterPattern: jsii.String("filterPattern"),
//   				LogRedactionConfiguration: &LogRedactionConfigurationProperty{
//   					CustomEntityConfig: &CustomEntityConfigProperty{
//   						CustomDataIdentifiers: &[]*string{
//   							jsii.String("customDataIdentifiers"),
//   						},
//   					},
//   					EntitiesToRedact: &[]*string{
//   						jsii.String("entitiesToRedact"),
//   					},
//   				},
//   				LogType: jsii.String("logType"),
//   			},
//   		},
//   		MaxOutputSize: &TrainedModelInferenceMaxOutputSizeProperty{
//   			Unit: jsii.String("unit"),
//   			Value: jsii.Number(123),
//   		},
//   	},
//   	TrainedModels: &TrainedModelsConfigurationPolicyProperty{
//   		ContainerLogs: &[]interface{}{
//   			&LogsConfigurationPolicyProperty{
//   				AllowedAccountIds: &[]*string{
//   					jsii.String("allowedAccountIds"),
//   				},
//   				FilterPattern: jsii.String("filterPattern"),
//   				LogRedactionConfiguration: &LogRedactionConfigurationProperty{
//   					CustomEntityConfig: &CustomEntityConfigProperty{
//   						CustomDataIdentifiers: &[]*string{
//   							jsii.String("customDataIdentifiers"),
//   						},
//   					},
//   					EntitiesToRedact: &[]*string{
//   						jsii.String("entitiesToRedact"),
//   					},
//   				},
//   				LogType: jsii.String("logType"),
//   			},
//   		},
//   		ContainerMetrics: &MetricsConfigurationPolicyProperty{
//   			NoiseLevel: jsii.String("noiseLevel"),
//   		},
//   		MaxArtifactSize: &TrainedModelArtifactMaxSizeProperty{
//   			Unit: jsii.String("unit"),
//   			Value: jsii.Number(123),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cleanroomsml-configuredmodelalgorithmassociation-privacyconfigurationpolicies.html
//
type CfnConfiguredModelAlgorithmAssociationPropsMixin_PrivacyConfigurationPoliciesProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cleanroomsml-configuredmodelalgorithmassociation-privacyconfigurationpolicies.html#cfn-cleanroomsml-configuredmodelalgorithmassociation-privacyconfigurationpolicies-trainedmodelexports
	//
	TrainedModelExports interface{} `field:"optional" json:"trainedModelExports" yaml:"trainedModelExports"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cleanroomsml-configuredmodelalgorithmassociation-privacyconfigurationpolicies.html#cfn-cleanroomsml-configuredmodelalgorithmassociation-privacyconfigurationpolicies-trainedmodelinferencejobs
	//
	TrainedModelInferenceJobs interface{} `field:"optional" json:"trainedModelInferenceJobs" yaml:"trainedModelInferenceJobs"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cleanroomsml-configuredmodelalgorithmassociation-privacyconfigurationpolicies.html#cfn-cleanroomsml-configuredmodelalgorithmassociation-privacyconfigurationpolicies-trainedmodels
	//
	TrainedModels interface{} `field:"optional" json:"trainedModels" yaml:"trainedModels"`
}

