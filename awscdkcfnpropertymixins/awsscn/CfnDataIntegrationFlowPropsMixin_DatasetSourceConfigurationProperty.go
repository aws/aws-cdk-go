package awsscn


// The dataset source configuration parameters.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_scn as scn } from '@aws-cdk/cfn-property-mixins';
//   const datasetSourceConfigurationProperty: scn.CfnDataIntegrationFlowPropsMixin.DatasetSourceConfigurationProperty = {
//     datasetIdentifier: 'datasetIdentifier',
//     options: {
//       dedupeRecords: false,
//       dedupeStrategy: {
//         fieldPriority: {
//           fields: [{
//             name: 'name',
//             sortOrder: 'sortOrder',
//           }],
//         },
//         type: 'type',
//       },
//       loadType: 'loadType',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataintegrationflow-datasetsourceconfiguration.html
//
type CfnDataIntegrationFlowPropsMixin_DatasetSourceConfigurationProperty struct {
	// The ARN of the dataset.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataintegrationflow-datasetsourceconfiguration.html#cfn-scn-dataintegrationflow-datasetsourceconfiguration-datasetidentifier
	//
	DatasetIdentifier *string `field:"optional" json:"datasetIdentifier" yaml:"datasetIdentifier"`
	// The dataset options.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataintegrationflow-datasetsourceconfiguration.html#cfn-scn-dataintegrationflow-datasetsourceconfiguration-options
	//
	Options interface{} `field:"optional" json:"options" yaml:"options"`
}

