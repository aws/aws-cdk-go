package awsiam


// Properties for a new PolicyDocument.
//
// Example:
//   streamPolicy := iam.NewPolicyDocument(&PolicyDocumentProps{
//   	Statements: &[]PolicyStatement{
//   		iam.NewPolicyStatement(&PolicyStatementProps{
//   			Actions: &[]*string{
//   				jsii.String("dynamodb:DescribeStream"),
//   				jsii.String("dynamodb:GetRecords"),
//   				jsii.String("dynamodb:GetShardIterator"),
//   			},
//   			Principals: &[]IPrincipal{
//   				iam.NewAccountRootPrincipal(),
//   			},
//   			Resources: &[]*string{
//   				jsii.String("*"),
//   			},
//   		}),
//   	},
//   })
//
//   dynamodb.NewTableV2(this, jsii.String("GlobalTable"), &TablePropsV2{
//   	PartitionKey: &Attribute{
//   		Name: jsii.String("pk"),
//   		Type: dynamodb.AttributeType_STRING,
//   	},
//   	DynamoStream: dynamodb.StreamViewType_NEW_AND_OLD_IMAGES,
//   	StreamResourcePolicy: streamPolicy,
//   	Replicas: &[]ReplicaTableProps{
//   		&ReplicaTableProps{
//   			Region: jsii.String("us-west-2"),
//   			StreamResourcePolicy: streamPolicy,
//   		},
//   	},
//   })
//
type PolicyDocumentProps struct {
	// Automatically assign Statement Ids to all statements.
	// Default: false.
	//
	AssignSids *bool `field:"optional" json:"assignSids" yaml:"assignSids"`
	// Try to minimize the policy by merging statements.
	//
	// To avoid overrunning the maximum policy size, combine statements if they produce
	// the same result. Merging happens according to the following rules:
	//
	// - The Effect of both statements is the same
	// - Neither of the statements have a 'Sid'
	// - Combine Principals if the rest of the statement is exactly the same.
	// - Combine Resources if the rest of the statement is exactly the same.
	// - Combine Actions if the rest of the statement is exactly the same.
	// - We will never combine NotPrincipals, NotResources or NotActions, because doing
	//   so would change the meaning of the policy document.
	// Default: - false, unless the feature flag `@aws-cdk/aws-iam:minimizePolicies` is set.
	//
	Minimize *bool `field:"optional" json:"minimize" yaml:"minimize"`
	// Initial statements to add to the policy document.
	// Default: - No statements.
	//
	Statements *[]PolicyStatement `field:"optional" json:"statements" yaml:"statements"`
}

