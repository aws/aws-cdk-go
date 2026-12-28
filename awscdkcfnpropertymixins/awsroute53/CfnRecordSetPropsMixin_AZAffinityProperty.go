package awsroute53


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_route53 as route53 } from '@aws-cdk/cfn-property-mixins';
//   const aZAffinityProperty: route53.CfnRecordSetPropsMixin.AZAffinityProperty = {
//     locationId: 'locationId',
//     locationType: 'locationType',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-recordset-azaffinity.html
//
type CfnRecordSetPropsMixin_AZAffinityProperty struct {
	// The ID of the location, for example an Availability Zone ID such as use1-az1, or a Region such as us-east-1.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-recordset-azaffinity.html#cfn-route53-recordset-azaffinity-locationid
	//
	LocationId *string `field:"optional" json:"locationId" yaml:"locationId"`
	// The type of the source location that the record set's answers apply to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-recordset-azaffinity.html#cfn-route53-recordset-azaffinity-locationtype
	//
	LocationType *string `field:"optional" json:"locationType" yaml:"locationType"`
}

