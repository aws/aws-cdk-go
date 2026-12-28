package awsscn


// The DataIntegrationFlow target parameters.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_scn as scn } from '@aws-cdk/cfn-property-mixins';
//   const dataIntegrationFlowTargetProperty: scn.CfnDataIntegrationFlowPropsMixin.DataIntegrationFlowTargetProperty = {
//     datasetTarget: {
//       datasetIdentifier: 'datasetIdentifier',
//       options: {
//         dedupeRecords: false,
//         dedupeStrategy: {
//           fieldPriority: {
//             fields: [{
//               name: 'name',
//               sortOrder: 'sortOrder',
//             }],
//           },
//           type: 'type',
//         },
//         loadType: 'loadType',
//       },
//     },
//     targetType: 'targetType',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataintegrationflow-dataintegrationflowtarget.html
//
type CfnDataIntegrationFlowPropsMixin_DataIntegrationFlowTargetProperty struct {
	// The dataset target configuration parameters.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataintegrationflow-dataintegrationflowtarget.html#cfn-scn-dataintegrationflow-dataintegrationflowtarget-datasettarget
	//
	DatasetTarget interface{} `field:"optional" json:"datasetTarget" yaml:"datasetTarget"`
	// The target type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataintegrationflow-dataintegrationflowtarget.html#cfn-scn-dataintegrationflow-dataintegrationflowtarget-targettype
	//
	TargetType *string `field:"optional" json:"targetType" yaml:"targetType"`
}

