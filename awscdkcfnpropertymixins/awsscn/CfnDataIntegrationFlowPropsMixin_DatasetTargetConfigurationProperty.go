package awsscn


// The dataset target configuration parameters.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_scn as scn } from '@aws-cdk/cfn-property-mixins';
//   const datasetTargetConfigurationProperty: scn.CfnDataIntegrationFlowPropsMixin.DatasetTargetConfigurationProperty = {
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataintegrationflow-datasettargetconfiguration.html
//
type CfnDataIntegrationFlowPropsMixin_DatasetTargetConfigurationProperty struct {
	// The dataset ARN.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataintegrationflow-datasettargetconfiguration.html#cfn-scn-dataintegrationflow-datasettargetconfiguration-datasetidentifier
	//
	DatasetIdentifier *string `field:"optional" json:"datasetIdentifier" yaml:"datasetIdentifier"`
	// The dataset options.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataintegrationflow-datasettargetconfiguration.html#cfn-scn-dataintegrationflow-datasettargetconfiguration-options
	//
	Options interface{} `field:"optional" json:"options" yaml:"options"`
}

