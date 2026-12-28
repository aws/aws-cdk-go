package awsroute53


// The object that is specified in resource record set object when you are linking a resource record set to a CIDR location.
//
// A `LocationName` with an asterisk “*” can be used to create a default CIDR record. `CollectionId` is still required for default record.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_route53 as route53 } from '@aws-cdk/cfn-property-mixins';
//   const cidrRoutingConfigProperty: route53.CfnRecordSetPropsMixin.CidrRoutingConfigProperty = {
//     collectionId: 'collectionId',
//     locationName: 'locationName',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-recordset-cidrroutingconfig.html
//
type CfnRecordSetPropsMixin_CidrRoutingConfigProperty struct {
	// The CIDR collection ID.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-recordset-cidrroutingconfig.html#cfn-route53-recordset-cidrroutingconfig-collectionid
	//
	CollectionId *string `field:"optional" json:"collectionId" yaml:"collectionId"`
	// The CIDR collection location name.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-recordset-cidrroutingconfig.html#cfn-route53-recordset-cidrroutingconfig-locationname
	//
	LocationName *string `field:"optional" json:"locationName" yaml:"locationName"`
}

