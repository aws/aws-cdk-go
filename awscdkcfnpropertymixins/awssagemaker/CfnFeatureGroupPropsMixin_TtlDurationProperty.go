package awssagemaker


// Time to live duration, where the record is hard deleted after the expiration time is reached;
//
// `ExpiresAt` = `EventTime` + `TtlDuration` . For information on HardDelete, see the [DeleteRecord](https://docs.aws.amazon.com/sagemaker/latest/APIReference/API_feature_store_DeleteRecord.html) API in the Amazon SageMaker API Reference guide.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const ttlDurationProperty: sagemaker.CfnFeatureGroupPropsMixin.TtlDurationProperty = {
//     unit: 'unit',
//     value: 123,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-featuregroup-ttlduration.html
//
type CfnFeatureGroupPropsMixin_TtlDurationProperty struct {
	// `TtlDuration` time unit.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-featuregroup-ttlduration.html#cfn-sagemaker-featuregroup-ttlduration-unit
	//
	Unit *string `field:"optional" json:"unit" yaml:"unit"`
	// `TtlDuration` time value.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-featuregroup-ttlduration.html#cfn-sagemaker-featuregroup-ttlduration-value
	//
	Value *float64 `field:"optional" json:"value" yaml:"value"`
}

